package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Dhaval-pathak/flash-sale-ticketing-system/internal/domain"
	"github.com/Dhaval-pathak/flash-sale-ticketing-system/internal/ops"
	"github.com/Dhaval-pathak/flash-sale-ticketing-system/internal/ratelimit"
	"github.com/jackc/pgx/v5/pgxpool"
)

type fakeRepo struct {
	mu           sync.Mutex
	stock        int
	reservations map[string]domain.ReservationDetail
	idempotency  map[string]string
	orders       map[string]domain.CheckoutResponse
	outbox       []domain.OutboxEvent
	seq          int
}

func newFakeRepo(initialVIP int) *fakeRepo {
	return &fakeRepo{
		stock:        initialVIP,
		reservations: make(map[string]domain.ReservationDetail),
		idempotency:  make(map[string]string),
		orders:       make(map[string]domain.CheckoutResponse),
	}
}

func (f *fakeRepo) Ping(context.Context) error  { return nil }
func (f *fakeRepo) PoolStat() *pgxpool.Stat     { return nil }
func (f *fakeRepo) OutboxCounts(context.Context) (int, int, int, error) {
	return 0, len(f.outbox), 0, nil
}

func (f *fakeRepo) ListUsers(context.Context) ([]domain.User, error) {
	return []domain.User{{ID: "usr_alice", Name: "Aarav Mehta", Email: "aarav.mehta@stagedrop.in"}}, nil
}

func (f *fakeRepo) ListEvents(context.Context) ([]domain.EventTier, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return []domain.EventTier{{
		EventID:           "evt_diljit_blr",
		Title:             "Diljit Dosanjh — Dil-Luminati Arena",
		Category:          "Music",
		City:              "Bengaluru",
		Venue:             "M. Chinnaswamy Arena",
		ImageURL:          "/assets/events/diljit-luminati.jpg",
		BadgeLabel:        "Flash Drop",
		ShowtimeID:        "evt_diljit_blr_st1",
		SlotLabel:         "05:30 PM",
		FormatLabel:       "SUNSET",
		TicketType:        "VIP",
		TotalCapacity:     20,
		RemainingCapacity: f.stock,
		BasePrice:         "4999.00",
		Price:             "4999.00",
		SurgeEnabled:      true,
		PriceReason:       "Early Bird",
	}}, nil
}

func (f *fakeRepo) ListEventSummaries(ctx context.Context) ([]domain.EventSummary, error) {
	tiers, _ := f.ListEvents(ctx)
	return []domain.EventSummary{{
		EventID:        "evt_diljit_blr",
		Title:          "Diljit Dosanjh — Dil-Luminati Arena",
		Category:       "Music",
		City:           "Bengaluru",
		Venue:          "M. Chinnaswamy Arena",
		ImageURL:       "/assets/events/diljit-luminati.jpg",
		LowestPrice:    "4999.00",
		TotalRemaining: tiers[0].RemainingCapacity,
		TotalCapacity:  20,
		ShowtimesCount: 3,
		Tiers:          tiers,
	}}, nil
}

func (f *fakeRepo) GetEvent(_ context.Context, eventID string) ([]domain.EventTier, error) {
	if eventID != "evt_diljit_blr" {
		return nil, domain.ErrNotFound
	}
	return f.ListEvents(context.Background())
}

func (f *fakeRepo) GetEventSeats(ctx context.Context, eventID, showtimeID string) (*domain.EventSeatsResponse, error) {
	sums, _ := f.ListEventSummaries(ctx)
	if eventID != "evt_diljit_blr" {
		return nil, domain.ErrNotFound
	}
	if showtimeID == "" {
		showtimeID = "evt_diljit_blr_st1"
	}
	return &domain.EventSeatsResponse{
		Event: sums[0],
		Showtimes: []domain.Showtime{
			{ID: "evt_diljit_blr_st1", EventID: eventID, SlotLabel: "05:30 PM", FormatLabel: "SUNSET", SortOrder: 1},
		},
		ActiveShowtimeID: showtimeID,
		Tiers:            sums[0].Tiers,
		Seats:            []domain.Seat{{ID: showtimeID + "_J4", EventID: eventID, ShowtimeID: showtimeID, TicketType: "VIP", RowLabel: "J", SeatNumber: 4, Label: "J4", Status: "AVAILABLE", IsBestSeat: true, SeatKind: "STANDARD", Price: "4999.00"}},
	}, nil
}

func (f *fakeRepo) UpdatePricing(_ context.Context, req domain.PricingUpdateRequest) (*domain.EventTier, error) {
	return &domain.EventTier{EventID: req.EventID, TicketType: req.TicketType, BasePrice: fmt.Sprintf("%.2f", req.BasePrice), SurgeEnabled: req.SurgeEnabled}, nil
}

func (f *fakeRepo) ListReservations(_ context.Context, userID string) ([]domain.ReservationItem, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([]domain.ReservationItem, 0)
	for _, r := range f.reservations {
		if userID == "" || r.UserID == userID {
			out = append(out, domain.ReservationItem{
				ReservationID: r.ID,
				UserID:        r.UserID,
				UserName:      r.UserName,
				EventID:       r.EventID,
				EventTitle:    r.EventTitle,
				TicketType:    r.TicketType,
				Quantity:      r.Quantity,
				Status:        r.Status,
				ExpiresAt:     r.ExpiresAt,
				CreatedAt:     r.CreatedAt,
			})
		}
	}
	return out, nil
}

func (f *fakeRepo) GetReservation(_ context.Context, id string) (*domain.ReservationDetail, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	r, ok := f.reservations[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return &r, nil
}

func (f *fakeRepo) Reserve(_ context.Context, req domain.ReserveRequest) (*domain.ReserveResponse, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	if req.EventID == "" || req.TicketType == "" {
		return nil, domain.ErrBadRequest
	}
	qty := req.Quantity
	if len(req.SeatIDs) > 0 {
		qty = len(req.SeatIDs)
	}
	if qty == 0 {
		qty = 1
	}

	if req.IdempotencyKey != "" {
		if existingID, ok := f.idempotency[req.IdempotencyKey]; ok {
			r := f.reservations[existingID]
			return &domain.ReserveResponse{
				Message:       "Reservation retrieved from idempotency key",
				ReservationID: r.ID,
				UserID:        r.UserID,
				EventID:       r.EventID,
				TicketType:    r.TicketType,
				Quantity:      r.Quantity,
				Status:        r.Status,
				ExpiresAt:     r.ExpiresAt,
				Replayed:      true,
			}, nil
		}
	}

	if f.stock < qty {
		return nil, &domain.StockConflictError{Remaining: f.stock, Requested: qty}
	}

	f.stock -= qty
	f.seq++
	id := fmt.Sprintf("res_%d", f.seq)
	exp := time.Now().Add(5 * time.Minute)
	if req.ExpiresInSeconds < 0 {
		exp = time.Now().Add(-10 * time.Second)
	}
	uid := req.UserID
	if uid == "" {
		uid = "usr_alice"
	}

	f.reservations[id] = domain.ReservationDetail{
		ID:         id,
		UserID:     uid,
		UserName:   "Aarav Mehta",
		EventID:    req.EventID,
		EventTitle: "Diljit Dosanjh — Dil-Luminati Arena",
		TicketType: req.TicketType,
		Quantity:   qty,
		Status:     "PENDING",
		ExpiresAt:  exp,
		CreatedAt:  time.Now(),
	}
	if req.IdempotencyKey != "" {
		f.idempotency[req.IdempotencyKey] = id
	}

	return &domain.ReserveResponse{
		ReservationID: id,
		UserID:        uid,
		EventID:       req.EventID,
		TicketType:    req.TicketType,
		Quantity:      qty,
		TotalPrice:    "4999.00",
		Status:        "PENDING",
		ExpiresAt:     exp,
	}, nil
}

func (f *fakeRepo) Checkout(_ context.Context, reservationID string, _ domain.CheckoutRequest) (*domain.CheckoutResponse, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	if ord, ok := f.orders[reservationID]; ok {
		ord.Replayed = true
		return &ord, nil
	}
	r, ok := f.reservations[reservationID]
	if !ok {
		return nil, domain.ErrNotFound
	}
	if r.Status == "EXPIRED" || !r.ExpiresAt.After(time.Now()) {
		return nil, domain.ErrReservationExpired
	}
	r.Status = "PAID"
	f.reservations[reservationID] = r
	ord := domain.CheckoutResponse{
		Message:       "Checkout successful",
		OrderID:       "ord_" + reservationID,
		ReservationID: reservationID,
		UserID:        r.UserID,
		EventID:       r.EventID,
		TicketType:    r.TicketType,
		Quantity:      r.Quantity,
		Amount:        "4999.00",
		Status:        "PAID",
		CreatedAt:     time.Now(),
	}
	f.orders[reservationID] = ord
	return &ord, nil
}

func (f *fakeRepo) ListOrders(context.Context, string) ([]domain.OrderItem, error) {
	return []domain.OrderItem{}, nil
}

func (f *fakeRepo) GetOrder(_ context.Context, id string) (*domain.OrderItem, error) {
	return nil, domain.ErrNotFound
}

func (f *fakeRepo) ExpirePendingReservations(context.Context) (*domain.ExpireResult, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	restored := make([]domain.RestoredReservation, 0)
	for id, r := range f.reservations {
		if r.Status == "PENDING" && !r.ExpiresAt.After(time.Now()) {
			r.Status = "EXPIRED"
			f.reservations[id] = r
			f.stock += r.Quantity
			restored = append(restored, domain.RestoredReservation{
				ReservationID: id,
				TicketType:    r.TicketType,
				Quantity:      r.Quantity,
			})
		}
	}
	return &domain.ExpireResult{
		Message:      "Expiration sweep completed",
		ExpiredCount: len(restored),
		Restored:     restored,
	}, nil
}

func (f *fakeRepo) AdminReset(context.Context) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.stock = 10
	f.reservations = make(map[string]domain.ReservationDetail)
	f.orders = make(map[string]domain.CheckoutResponse)
	return nil
}

func (f *fakeRepo) ListOutbox(context.Context, int) ([]domain.OutboxEvent, error) {
	return f.outbox, nil
}

func (f *fakeRepo) LoadTelemetryState(context.Context) ([]byte, error) {
	return nil, nil
}

func (f *fakeRepo) SaveTelemetryState(context.Context, []byte) error {
	return nil
}

func TestHandlers_ConcurrentReservationsNeverOversell(t *testing.T) {
	repo := newFakeRepo(5)
	router := NewRouter(repo, ratelimit.NewMemoryLimiter(1000, time.Minute), nil, nil, nil)

	var created atomic.Int64
	var conflicts atomic.Int64
	var wg sync.WaitGroup

	const racers = 50
	wg.Add(racers)
	for i := 0; i < racers; i++ {
		go func(idx int) {
			defer wg.Done()
			body, _ := json.Marshal(domain.ReserveRequest{
				UserID:     fmt.Sprintf("usr_%d", idx),
				EventID:    "evt_diljit_blr",
				TicketType: "VIP",
				Quantity:   1,
			})
			req := httptest.NewRequest(http.MethodPost, "/api/reserve", bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)

			switch rec.Code {
			case http.StatusCreated:
				created.Add(1)
			case http.StatusConflict:
				conflicts.Add(1)
			default:
				t.Errorf("unexpected status %d: %s", rec.Code, rec.Body.String())
			}
		}(i)
	}
	wg.Wait()

	if created.Load() != 5 {
		t.Fatalf("expected strictly 5 reservations created, got %d", created.Load())
	}
	if conflicts.Load() != 45 {
		t.Fatalf("expected strictly 45 conflicts, got %d", conflicts.Load())
	}
	if repo.stock != 0 {
		t.Fatalf("expected remaining stock 0, got %d", repo.stock)
	}
}

func TestHandlers_IdempotencyAndExpiredCheckoutAndRateLimit(t *testing.T) {
	repo := newFakeRepo(10)
	tracker := ops.NewTracker(ops.BrokerStats{ActiveBroker: "redis", TopicOrStream: "flashsale:events"})
	router := NewRouter(repo, ratelimit.NewMemoryLimiter(5, time.Minute), nil, tracker, nil)

	payload := `{"userId":"usr_alice","eventId":"evt_diljit_blr","ticketType":"VIP","quantity":2,"idempotencyKey":"idem_abc"}`
	req1 := httptest.NewRequest(http.MethodPost, "/api/reserve", bytes.NewBufferString(payload))
	rec1 := httptest.NewRecorder()
	router.ServeHTTP(rec1, req1)
	if rec1.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d", rec1.Code)
	}

	req2 := httptest.NewRequest(http.MethodPost, "/api/reserve", bytes.NewBufferString(payload))
	rec2 := httptest.NewRecorder()
	router.ServeHTTP(rec2, req2)
	if rec2.Code != http.StatusOK {
		t.Fatalf("expected 200 replay, got %d", rec2.Code)
	}

	expPayload := `{"userId":"usr_alice","eventId":"evt_diljit_blr","ticketType":"VIP","quantity":1,"expiresInSeconds":-1}`
	expReq := httptest.NewRequest(http.MethodPost, "/api/reserve", bytes.NewBufferString(expPayload))
	expRec := httptest.NewRecorder()
	router.ServeHTTP(expRec, expReq)
	var expResp domain.ReserveResponse
	_ = json.Unmarshal(expRec.Body.Bytes(), &expResp)

	chkReq := httptest.NewRequest(http.MethodPost, "/api/checkout/"+expResp.ReservationID, nil)
	chkRec := httptest.NewRecorder()
	router.ServeHTTP(chkRec, chkReq)
	if chkRec.Code != http.StatusGone {
		t.Fatalf("expected 410 Gone on expired hold, got %d", chkRec.Code)
	}

	for i := 0; i < 3; i++ {
		r := httptest.NewRequest(http.MethodPost, "/api/reserve", bytes.NewBufferString(payload))
		w := httptest.NewRecorder()
		router.ServeHTTP(w, r)
	}
	r429 := httptest.NewRequest(http.MethodPost, "/api/reserve", bytes.NewBufferString(payload))
	w429 := httptest.NewRecorder()
	router.ServeHTTP(w429, r429)
	if w429.Code != http.StatusTooManyRequests {
		t.Fatalf("expected 429 Too Many Requests, got %d", w429.Code)
	}

	// Verify Catalog, Seats & Telemetry endpoints
	catRec := httptest.NewRecorder()
	router.ServeHTTP(catRec, httptest.NewRequest(http.MethodGet, "/api/catalog", nil))
	if catRec.Code != http.StatusOK {
		t.Fatalf("expected 200 from /api/catalog, got %d", catRec.Code)
	}

	seatsRec := httptest.NewRecorder()
	router.ServeHTTP(seatsRec, httptest.NewRequest(http.MethodGet, "/api/events/evt_diljit_blr/seats", nil))
	if seatsRec.Code != http.StatusOK {
		t.Fatalf("expected 200 from /api/events/.../seats, got %d", seatsRec.Code)
	}

	telRec := httptest.NewRecorder()
	router.ServeHTTP(telRec, httptest.NewRequest(http.MethodGet, "/api/ops/telemetry", nil))
	if telRec.Code != http.StatusOK {
		t.Fatalf("expected 200 from /api/ops/telemetry, got %d", telRec.Code)
	}
	var snap ops.TelemetrySnapshot
	_ = json.Unmarshal(telRec.Body.Bytes(), &snap)
	if snap.TotalRequests < 5 || snap.RateLimit429 < 1 {
		t.Fatalf("expected telemetry to record requests and 429s, got %+v", snap)
	}
}

func TestAdminPasswordAuthAndProtectedRoutes(t *testing.T) {
	repo := newFakeRepo(20)
	router := NewRouterWithOptions(repo, ratelimit.NewMemoryLimiter(100, time.Minute), nil, nil, nil, RouterOptions{
		AdminPassword: "secret-stage-pass",
	})

	// 1. Unauthenticated requests to protected endpoints return 401
	for _, tc := range []struct {
		method string
		path   string
	}{
		{http.MethodPost, "/api/admin/reset"},
		{http.MethodPost, "/api/admin/burst-test"},
		{http.MethodGet, "/api/admin/burst-test/status"},
		{http.MethodPost, "/api/worker/expire-now"},
		{http.MethodPost, "/api/worker/relay-now"},
	} {
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(tc.method, tc.path, nil))
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("expected 401 for %s %s without token, got %d", tc.method, tc.path, rec.Code)
		}
	}

	// 2. Wrong password rejected with 401
	badLogin := httptest.NewRequest(http.MethodPost, "/api/admin/login", bytes.NewBufferString(`{"password":"wrong"}`))
	badRec := httptest.NewRecorder()
	router.ServeHTTP(badRec, badLogin)
	if badRec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for wrong password, got %d", badRec.Code)
	}

	// 3. Valid ENV password returns token & authorizes admin endpoints
	goodLogin := httptest.NewRequest(http.MethodPost, "/api/admin/login", bytes.NewBufferString(`{"password":"secret-stage-pass"}`))
	goodRec := httptest.NewRecorder()
	router.ServeHTTP(goodRec, goodLogin)
	if goodRec.Code != http.StatusOK {
		t.Fatalf("expected 200 for valid password, got %d (%s)", goodRec.Code, goodRec.Body.String())
	}
	var loginResp struct {
		Token string `json:"token"`
	}
	if err := json.Unmarshal(goodRec.Body.Bytes(), &loginResp); err != nil || loginResp.Token == "" {
		t.Fatalf("expected non-empty token, got %s", goodRec.Body.String())
	}

	sessReq := httptest.NewRequest(http.MethodGet, "/api/admin/session", nil)
	sessReq.Header.Set("Authorization", "Bearer "+loginResp.Token)
	sessRec := httptest.NewRecorder()
	router.ServeHTTP(sessRec, sessReq)
	var sessResp struct {
		Authenticated bool `json:"authenticated"`
	}
	_ = json.Unmarshal(sessRec.Body.Bytes(), &sessResp)
	if !sessResp.Authenticated {
		t.Fatalf("expected session authenticated=true")
	}

	resetReq := httptest.NewRequest(http.MethodPost, "/api/admin/reset", nil)
	resetReq.Header.Set("Authorization", "Bearer "+loginResp.Token)
	resetRec := httptest.NewRecorder()
	router.ServeHTTP(resetRec, resetReq)
	if resetRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on authenticated /api/admin/reset, got %d", resetRec.Code)
	}
}

func TestStaticSPAServingAndTelemetryIsolation(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "assets"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte("<html><body>StageDrop SPA</body></html>"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "assets", "app.js"), []byte("console.log('ok')"), 0o644); err != nil {
		t.Fatal(err)
	}

	tracker := ops.NewTracker(ops.BrokerStats{ActiveBroker: "redis", TopicOrStream: "flashsale:events"})
	router := NewRouterWithOptions(newFakeRepo(10), ratelimit.NewMemoryLimiter(50, time.Minute), nil, tracker, nil, RouterOptions{
		StaticDir: dir,
	})

	// 1. Root serves index.html
	rootRec := httptest.NewRecorder()
	router.ServeHTTP(rootRec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rootRec.Code != http.StatusOK || !strings.Contains(rootRec.Body.String(), "StageDrop SPA") {
		t.Fatalf("expected index.html at /, got %d (%s)", rootRec.Code, rootRec.Body.String())
	}

	// 2. Asset serves file directly with Cache-Control header
	assetRec := httptest.NewRecorder()
	router.ServeHTTP(assetRec, httptest.NewRequest(http.MethodGet, "/assets/app.js", nil))
	if assetRec.Code != http.StatusOK || !strings.Contains(assetRec.Body.String(), "console.log") {
		t.Fatalf("expected JS asset at /assets/app.js, got %d", assetRec.Code)
	}

	// 3. Unknown client route falls back to index.html
	spaRec := httptest.NewRecorder()
	router.ServeHTTP(spaRec, httptest.NewRequest(http.MethodGet, "/discover/events", nil))
	if spaRec.Code != http.StatusOK || !strings.Contains(spaRec.Body.String(), "StageDrop SPA") {
		t.Fatalf("expected SPA fallback at /discover/events, got %d", spaRec.Code)
	}

	// 4. Unknown /api route stays 404 JSON (never returns HTML)
	api404Rec := httptest.NewRecorder()
	router.ServeHTTP(api404Rec, httptest.NewRequest(http.MethodGet, "/api/does-not-exist", nil))
	if api404Rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404 on unknown /api path, got %d", api404Rec.Code)
	}

	// 5. Static asset fetches must not pollute API telemetry counters
	snap := tracker.Snapshot(ops.PoolStats{}, 0, 0, 0)
	if snap.TotalRequests != 1 {
		t.Fatalf("expected only /api/does-not-exist counted in telemetry, got TotalRequests=%d", snap.TotalRequests)
	}
}
