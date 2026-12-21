package httpapi

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	urlpath "path"
	"path/filepath"
	"strings"
	"sync/atomic"
	"time"

	"github.com/Dhaval-pathak/flash-sale-ticketing-system/internal/ops"
	"github.com/Dhaval-pathak/flash-sale-ticketing-system/internal/ratelimit"
	"github.com/Dhaval-pathak/flash-sale-ticketing-system/internal/store"
	"github.com/Dhaval-pathak/flash-sale-ticketing-system/internal/worker"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

// Metrics tracks lock-free request and business counters exposed at GET /metrics.
type Metrics struct {
	ReservationsTotal    atomic.Int64
	ReservationsConflict atomic.Int64
	CheckoutsTotal       atomic.Int64
	RateLimitedTotal     atomic.Int64
	ExpirationSweeps     atomic.Int64
}

// RouterOptions configures optional HTTP server settings such as ENV admin auth and static SPA directory.
type RouterOptions struct {
	AdminPassword string
	StaticDir     string
}

// Server bundles HTTP dependencies for the StageDrop Flash-Sale API.
type Server struct {
	repo          store.TicketingRepository
	limiter       ratelimit.Limiter
	engine        *worker.Engine
	tracker       *ops.Tracker
	burst         *burstRunner
	logger        *slog.Logger
	metrics       Metrics
	adminPassword string
}

// NewRouter constructs the configured Chi router (legacy callers without an explicit admin password).
func NewRouter(repo store.TicketingRepository, limiter ratelimit.Limiter, engine *worker.Engine, tracker *ops.Tracker, logger *slog.Logger) http.Handler {
	return NewRouterWithOptions(repo, limiter, engine, tracker, logger, RouterOptions{})
}

// NewRouterWithOptions constructs the configured Chi router with explicit ENV admin authentication settings.
func NewRouterWithOptions(repo store.TicketingRepository, limiter ratelimit.Limiter, engine *worker.Engine, tracker *ops.Tracker, logger *slog.Logger, opts RouterOptions) http.Handler {
	if logger == nil {
		logger = slog.Default()
	}
	if tracker == nil {
		tracker = ops.NewTracker(ops.BrokerStats{ActiveBroker: "redis", TopicOrStream: "flashsale:events"})
	}

	s := &Server{
		repo:          repo,
		limiter:       limiter,
		engine:        engine,
		tracker:       tracker,
		burst:         newBurstRunner(),
		logger:        logger,
		adminPassword: strings.TrimSpace(opts.AdminPassword),
	}

	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Recoverer)
	r.Use(corsMiddleware)
	r.Use(s.telemetryMiddleware)

	r.Get("/health", s.handleHealth)
	r.Get("/metrics", s.handleMetrics)

	r.Route("/api", func(r chi.Router) {
		r.Get("/users", s.handleListUsers)
		r.Get("/catalog", s.handleListCatalog)
		r.Get("/events", s.handleListEvents)
		r.Get("/events/{eventId}", s.handleGetEvent)
		r.Get("/events/{eventId}/seats", s.handleGetEventSeats)

		r.Get("/reservations", s.handleListReservations)
		r.Get("/reservations/{id}", s.handleGetReservation)
		r.Post("/reserve", s.handleReserve)

		r.Post("/checkout/{reservationId}", s.handleCheckout)
		r.Get("/orders", s.handleListOrders)
		r.Get("/orders/{id}", s.handleGetOrder)

		r.Get("/outbox", s.handleListOutbox)
		r.Get("/ops/outbox", s.handleListOutbox)

		r.Post("/admin/login", s.handleAdminLogin)
		r.Get("/admin/session", s.handleAdminSession)
		r.Post("/admin/logout", s.handleAdminLogout)

		r.Group(func(admin chi.Router) {
			admin.Use(s.requireAdmin)
			admin.Post("/worker/expire-now", s.handleExpireNow)
			admin.Post("/worker/relay-now", s.handleRelayNow)

			admin.Post("/admin/reset", s.handleAdminReset)
			admin.Patch("/admin/pricing", s.handleUpdatePricing)
			admin.Post("/admin/pricing", s.handleUpdatePricing)
			admin.Post("/admin/burst-test", s.handleStartBurst)
			admin.Get("/admin/burst-test/status", s.handleBurstStatus)
			admin.Post("/admin/burst-test/stop", s.handleStopBurst)
		})

		r.Get("/ops/telemetry", s.handleGetTelemetry)
		r.Get("/ops/stream", s.handleTelemetryStream)
	})

	if staticDir := strings.TrimSpace(opts.StaticDir); staticDir != "" {
		if info, err := os.Stat(staticDir); err == nil && info.IsDir() {
			spa := spaStaticHandler(staticDir)
			r.NotFound(spa.ServeHTTP)
		}
	}

	return r
}

func spaStaticHandler(staticDir string) http.Handler {
	cleanRoot := filepath.Clean(staticDir)
	indexPath := filepath.Join(cleanRoot, "index.html")
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.NotFound(w, r)
			return
		}
		if r.URL.Path == "/api" || strings.HasPrefix(r.URL.Path, "/api/") {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "endpoint not found"})
			return
		}
		rel := strings.TrimPrefix(urlpath.Clean("/"+r.URL.Path), "/")
		if rel != "" && rel != "." {
			target := filepath.Join(cleanRoot, filepath.FromSlash(rel))
			if info, err := os.Stat(target); err == nil && !info.IsDir() {
				if strings.HasPrefix(rel, "assets/") {
					w.Header().Set("Cache-Control", "public, max-age=86400")
				}
				http.ServeFile(w, r, target)
				return
			}
		}
		w.Header().Set("Cache-Control", "no-cache")
		http.ServeFile(w, r, indexPath)
	})
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (sr *statusRecorder) WriteHeader(code int) {
	sr.status = code
	sr.ResponseWriter.WriteHeader(code)
}

func (sr *statusRecorder) Flush() {
	if fl, ok := sr.ResponseWriter.(http.Flusher); ok {
		fl.Flush()
	}
}

func (s *Server) telemetryMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodOptions {
			next.ServeHTTP(w, r)
			return
		}
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)
		lat := time.Since(start)

		path := r.URL.Path
		if !strings.HasPrefix(path, "/api/") && path != "/health" && path != "/metrics" {
			return
		}
		if strings.HasPrefix(path, "/api/ops/") || strings.HasPrefix(path, "/api/admin/burst-test/status") {
			return
		}

		errMsg := ""
		if rec.status >= 400 {
			errMsg = http.StatusText(rec.status)
		}
		s.tracker.Record(r.Method, path, rec.status, lat, r.URL.Query().Get("userId"), errMsg, "http")

		// Emit colorful CLI logs for mutations, errors, and non-polling traffic.
		isPoll := r.Method == http.MethodGet && (path == "/health" || path == "/api/events" || path == "/api/catalog" || path == "/api/reservations" || path == "/api/orders" || path == "/api/users")
		if !isPoll || rec.status >= 400 {
			lvl := slog.LevelInfo
			if rec.status >= 500 {
				lvl = slog.LevelError
			} else if rec.status >= 400 {
				lvl = slog.LevelWarn
			}
			s.logger.Log(r.Context(), lvl, "http request",
				"method", r.Method,
				"path", path,
				"status", rec.status,
				"latency_ms", fmt.Sprintf("%.2f", float64(lat.Microseconds())/1000.0),
				"req_id", middleware.GetReqID(r.Context()),
			)
		}
	})
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, Idempotency-Key")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func clientKey(r *http.Request, userID string) string {
	if strings.TrimSpace(userID) != "" {
		return "user:" + userID
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return "ip:" + r.RemoteAddr
	}
	return "ip:" + host
}

func (s *Server) handleMetrics(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
	_, _ = fmt.Fprintf(w,
		"# HELP flashsale_reservations_total Total successful ticket reservations.\n"+
			"# TYPE flashsale_reservations_total counter\n"+
			"flashsale_reservations_total %d\n"+
			"# HELP flashsale_reservations_conflict_total Total HTTP 409 inventory conflicts.\n"+
			"# TYPE flashsale_reservations_conflict_total counter\n"+
			"flashsale_reservations_conflict_total %d\n"+
			"# HELP flashsale_checkouts_total Total confirmed paid orders.\n"+
			"# TYPE flashsale_checkouts_total counter\n"+
			"flashsale_checkouts_total %d\n"+
			"# HELP flashsale_rate_limited_total Total HTTP 429 rate-limited requests.\n"+
			"# TYPE flashsale_rate_limited_total counter\n"+
			"flashsale_rate_limited_total %d\n"+
			"# HELP flashsale_expiration_sweeps_total Total expiration sweeps executed.\n"+
			"# TYPE flashsale_expiration_sweeps_total counter\n"+
			"flashsale_expiration_sweeps_total %d\n",
		s.metrics.ReservationsTotal.Load(),
		s.metrics.ReservationsConflict.Load(),
		s.metrics.CheckoutsTotal.Load(),
		s.metrics.RateLimitedTotal.Load(),
		s.metrics.ExpirationSweeps.Load(),
	)
}

func (s *Server) checkRateLimit(ctx context.Context, w http.ResponseWriter, key string) bool {
	if s.limiter == nil {
		return true
	}
	decision, err := s.limiter.Allow(ctx, key)
	if err != nil {
		return true
	}
	w.Header().Set("X-RateLimit-Remaining", fmt.Sprintf("%d", decision.Remaining))
	if !decision.Allowed {
		retryAfter := int(time.Until(decision.ResetAt).Seconds())
		if retryAfter < 1 {
			retryAfter = 1
		}
		w.Header().Set("Retry-After", fmt.Sprintf("%d", retryAfter))
		s.metrics.RateLimitedTotal.Add(1)
		writeJSON(w, http.StatusTooManyRequests, map[string]any{
			"error":      "Rate limit exceeded. Please slow down.",
			"retryAfter": retryAfter,
		})
		return false
	}
	return true
}
