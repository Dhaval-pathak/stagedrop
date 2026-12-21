package main

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/Dhaval-pathak/flash-sale-ticketing-system/internal/config"
	"github.com/Dhaval-pathak/flash-sale-ticketing-system/internal/httpapi"
	"github.com/Dhaval-pathak/flash-sale-ticketing-system/internal/logger"
	"github.com/Dhaval-pathak/flash-sale-ticketing-system/internal/ops"
	"github.com/Dhaval-pathak/flash-sale-ticketing-system/internal/ratelimit"
	"github.com/Dhaval-pathak/flash-sale-ticketing-system/internal/store"
	"github.com/Dhaval-pathak/flash-sale-ticketing-system/internal/worker"
	"github.com/redis/go-redis/v9"
)

func main() {
	cfg := config.Load()
	log := logger.New(cfg.LogFormat, os.Stdout)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	dbStore, err := connectWithRetry(ctx, cfg, log)
	if err != nil {
		log.Error("failed connecting to postgres", "error", err)
		os.Exit(1)
	}
	defer dbStore.Close()

	if err := dbStore.EnsureSchemaAndSeed(ctx); err != nil {
		log.Error("failed initializing schema and seed data", "error", err)
		os.Exit(1)
	}

	rdb := connectRedis(ctx, cfg.RedisURL, cfg.RedisTLSInsecure, log)
	if rdb != nil {
		defer func() { _ = rdb.Close() }()
	}

	limiter := ratelimit.NewRedisLimiter(rdb, cfg.RateLimitMax, cfg.RateLimitWindow)

	var pub worker.EventPublisher = worker.NewLogPublisher(log)
	brokerStats := ops.BrokerStats{ActiveBroker: "log", TopicOrStream: "stdout"}

	if (cfg.EventBroker == "kafka" || cfg.EventBroker == "auto") && len(cfg.KafkaBrokers) > 0 {
		if kPub, kErr := worker.NewKafkaPublisher(ctx, cfg.KafkaBrokers, cfg.KafkaTopic); kErr == nil {
			defer kPub.Close()
			pub = kPub
			brokerStats = ops.BrokerStats{
				ActiveBroker:   "kafka",
				BrokersAddress: strings.Join(cfg.KafkaBrokers, ","),
				TopicOrStream:  cfg.KafkaTopic,
			}
		} else {
			log.Warn("kafka unavailable, falling back to redis", "error", kErr)
		}
	}
	if brokerStats.ActiveBroker == "log" && rdb != nil {
		pub = worker.NewRedisStreamPublisher(rdb, cfg.RedisStreamKey)
		brokerStats = ops.BrokerStats{
			ActiveBroker:   "redis",
			BrokersAddress: redactBrokerURL(cfg.RedisURL),
			TopicOrStream:  cfg.RedisStreamKey,
		}
	}

	tracker := ops.NewTracker(brokerStats)
	restoreTelemetry(ctx, dbStore, tracker, log)
	relayEngine := worker.NewEngine(dbStore, pub, worker.Options{
		PoolSize:        cfg.WorkerPoolSize,
		BatchSize:       cfg.OutboxBatchSize,
		MaxAttempts:     cfg.OutboxMaxAttempts,
		BaseBackoff:     cfg.OutboxBaseBackoff,
		OutboxPollEvery: cfg.OutboxPollEvery,
		ExpirePollEvery: cfg.WorkerPollEvery,
		Logger:          log,
	})

	var workerWG sync.WaitGroup
	workerWG.Add(1)
	go func() {
		defer workerWG.Done()
		runTelemetryCheckpointer(ctx, dbStore, tracker, log)
	}()
	if cfg.EmbedWorker {
		workerWG.Add(1)
		go func() {
			defer workerWG.Done()
			log.Info("embedded outbox & expiration worker active inside API process")
			if err := relayEngine.Run(ctx); err != nil && !errors.Is(err, context.Canceled) {
				log.Error("embedded worker stopped with error", "error", err)
			}
		}()
	}

	router := httpapi.NewRouterWithOptions(dbStore, limiter, relayEngine, tracker, log, httpapi.RouterOptions{
		AdminPassword: cfg.AdminPassword,
		StaticDir:     cfg.StaticDir,
	})
	listenAddr := cfg.BindHost + ":" + cfg.APIPort
	srv := &http.Server{
		Addr:              listenAddr,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		log.Info("StageDrop Go API listening",
			"addr", listenAddr,
			"admin_configured", cfg.AdminPassword != "",
			"embed_worker", cfg.EmbedWorker,
			"static_dir", cfg.StaticDir,
			"broker", brokerStats.ActiveBroker,
			"log_format", cfg.LogFormat,
		)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	select {
	case err := <-errCh:
		log.Error("HTTP server error", "error", err)
		os.Exit(1)
	case <-ctx.Done():
		log.Info("shutting down HTTP server gracefully")
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Error("graceful shutdown failed", "error", err)
	}
	workerWG.Wait()
	flushTelemetry(shutdownCtx, dbStore, tracker, log)
}

func redactBrokerURL(raw string) string {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Host == "" {
		return "redis-managed"
	}
	if u.User != nil {
		return fmt.Sprintf("%s://***@%s", u.Scheme, u.Host)
	}
	return u.String()
}

func restoreTelemetry(ctx context.Context, dbStore *store.Store, tracker *ops.Tracker, log *slog.Logger) {
	raw, err := dbStore.LoadTelemetryState(ctx)
	if err != nil {
		log.Warn("could not load persisted telemetry state", "error", err)
		return
	}
	if len(raw) == 0 {
		return
	}
	var st ops.PersistedState
	if err := json.Unmarshal(raw, &st); err != nil {
		log.Warn("could not decode persisted telemetry state", "error", err)
		return
	}
	tracker.RestoreState(st)
	log.Info("restored telemetry checkpoint from postgres", "total_requests", st.TotalRequests)
}

func runTelemetryCheckpointer(ctx context.Context, dbStore *store.Store, tracker *ops.Tracker, log *slog.Logger) {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	lastTotal := tracker.TotalRequests.Load()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			curTotal := tracker.TotalRequests.Load()
			if curTotal == lastTotal {
				continue
			}
			saveCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
			if flushTelemetryErr(saveCtx, dbStore, tracker) == nil {
				lastTotal = curTotal
			} else {
				log.Debug("telemetry checkpoint skipped under load")
			}
			cancel()
		}
	}
}

func flushTelemetry(ctx context.Context, dbStore *store.Store, tracker *ops.Tracker, log *slog.Logger) {
	if err := flushTelemetryErr(ctx, dbStore, tracker); err != nil {
		log.Warn("failed final telemetry checkpoint", "error", err)
	}
}

func flushTelemetryErr(ctx context.Context, dbStore *store.Store, tracker *ops.Tracker) error {
	raw, err := json.Marshal(tracker.ExportState())
	if err != nil {
		return err
	}
	return dbStore.SaveTelemetryState(ctx, raw)
}

func connectWithRetry(ctx context.Context, cfg config.Config, log *slog.Logger) (*store.Store, error) {
	var lastErr error
	for attempt := 1; attempt <= 10; attempt++ {
		s, err := store.NewWithOptions(ctx, cfg.DatabaseURL, store.PoolOptions{
			MaxConns: cfg.DBMaxConns,
			MinConns: cfg.DBMinConns,
		})
		if err == nil {
			return s, nil
		}
		lastErr = err
		log.Warn("waiting for postgres", "attempt", attempt, "error", err)
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(2 * time.Second):
		}
	}
	return nil, lastErr
}

func connectRedis(ctx context.Context, redisURL string, tlsInsecure bool, log *slog.Logger) *redis.Client {
	opts, err := redis.ParseURL(redisURL)
	if err != nil {
		log.Warn("invalid redis URL; using in-memory rate limit fallback", "error", err)
		return nil
	}
	if tlsInsecure {
		if opts.TLSConfig == nil {
			opts.TLSConfig = &tls.Config{InsecureSkipVerify: true}
		} else {
			opts.TLSConfig.InsecureSkipVerify = true
		}
	}
	rdb := redis.NewClient(opts)
	pingCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	if err := rdb.Ping(pingCtx).Err(); err != nil {
		log.Warn("redis unreachable at startup; using fallback", "error", err)
	}
	return rdb
}
