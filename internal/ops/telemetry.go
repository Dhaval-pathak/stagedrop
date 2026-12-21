package ops

import (
	"sort"
	"sync"
	"sync/atomic"
	"time"
)

// RequestEvent captures an HTTP request or backend error for the live Telemetry UI.
type RequestEvent struct {
	ID         int64     `json:"id"`
	Timestamp  time.Time `json:"timestamp"`
	Method     string    `json:"method"`
	Path       string    `json:"path"`
	Status     int       `json:"status"`
	LatencyMs  float64   `json:"latencyMs"`
	UserID     string    `json:"userId,omitempty"`
	ErrorMsg   string    `json:"error,omitempty"`
	Source     string    `json:"source"` // "http" | "burst" | "worker"
}

// BrokerStats snapshots outbox and Kafka/Redis event broker health.
type BrokerStats struct {
	ActiveBroker   string `json:"activeBroker"`
	BrokersAddress string `json:"brokersAddress,omitempty"`
	TopicOrStream  string `json:"topicOrStream"`
	PendingCount   int    `json:"pendingCount"`
	PublishedCount int    `json:"publishedCount"`
	DeadLetterCount int   `json:"deadLetterCount"`
	ConsumerOffset int64  `json:"consumerOffset"`
	ConsumerLag    int64  `json:"consumerLag"`
}

// PoolStats mirrors pgxpool utilization.
type PoolStats struct {
	TotalConns    int32 `json:"totalConns"`
	AcquiredConns int32 `json:"acquiredConns"`
	IdleConns     int32 `json:"idleConns"`
	MaxConns      int32 `json:"maxConns"`
}

// TelemetrySnapshot is served at GET /api/ops/telemetry and pushed over SSE.
type TelemetrySnapshot struct {
	Timestamp     time.Time      `json:"timestamp"`
	TotalRequests int64          `json:"totalRequests"`
	Success2xx    int64          `json:"success2xx"`
	Conflict409   int64          `json:"conflict409"`
	Expired410    int64          `json:"expired410"`
	RateLimit429  int64          `json:"rateLimit429"`
	Error5xx      int64          `json:"error5xx"`
	ClientErr4xx  int64          `json:"clientErr4xx"`
	P50Ms         float64        `json:"p50Ms"`
	P95Ms         float64        `json:"p95Ms"`
	P99Ms         float64        `json:"p99Ms"`
	Pool          PoolStats      `json:"pool"`
	Broker        BrokerStats    `json:"broker"`
	RecentEvents  []RequestEvent `json:"recentEvents"`
}

// Tracker aggregates thread-safe counters, latency percentiles, and recent request/error events.
type Tracker struct {
	TotalRequests atomic.Int64
	Success2xx    atomic.Int64
	Conflict409   atomic.Int64
	Expired410    atomic.Int64
	RateLimit429  atomic.Int64
	Error5xx      atomic.Int64
	ClientErr4xx  atomic.Int64
	seq           atomic.Int64

	mu           sync.RWMutex
	ring         []RequestEvent
	ringCap      int
	latencies    []float64
	latCap       int
	broker       BrokerStats
	subscribers  map[chan TelemetrySnapshot]struct{}
}

// NewTracker constructs a Telemetry Tracker retaining up to 200 recent events and 1000 latency samples.
func NewTracker(broker BrokerStats) *Tracker {
	return &Tracker{
		ring:        make([]RequestEvent, 0, 200),
		ringCap:     200,
		latencies:   make([]float64, 0, 1000),
		latCap:      1000,
		broker:      broker,
		subscribers: make(map[chan TelemetrySnapshot]struct{}),
	}
}

// Record logs one HTTP or burst event into atomic counters and the bounded ring buffer.
func (t *Tracker) Record(method, path string, status int, latency time.Duration, userID, errMsg, source string) {
	t.TotalRequests.Add(1)
	switch {
	case status >= 200 && status < 300:
		t.Success2xx.Add(1)
	case status == 409:
		t.Conflict409.Add(1)
	case status == 410:
		t.Expired410.Add(1)
	case status == 429:
		t.RateLimit429.Add(1)
	case status >= 400 && status < 500:
		t.ClientErr4xx.Add(1)
	case status >= 500:
		t.Error5xx.Add(1)
	}

	ms := float64(latency.Microseconds()) / 1000.0
	evt := RequestEvent{
		ID:        t.seq.Add(1),
		Timestamp: time.Now(),
		Method:    method,
		Path:      path,
		Status:    status,
		LatencyMs: ms,
		UserID:    userID,
		ErrorMsg:  errMsg,
		Source:    source,
	}

	t.mu.Lock()
	if len(t.ring) >= t.ringCap {
		copy(t.ring, t.ring[1:])
		t.ring[len(t.ring)-1] = evt
	} else {
		t.ring = append(t.ring, evt)
	}

	if len(t.latencies) >= t.latCap {
		copy(t.latencies, t.latencies[1:])
		t.latencies[len(t.latencies)-1] = ms
	} else {
		t.latencies = append(t.latencies, ms)
	}
	t.mu.Unlock()
}

// RecordSample updates atomic counters on every call and records latency/events into the ring buffer when sample=true (used by 100k burst mode).
func (t *Tracker) RecordSample(method, path string, status int, latency time.Duration, errMsg, source string, sample bool) {
	t.TotalRequests.Add(1)
	switch {
	case status >= 200 && status < 300:
		t.Success2xx.Add(1)
	case status == 409:
		t.Conflict409.Add(1)
	case status == 410:
		t.Expired410.Add(1)
	case status == 429:
		t.RateLimit429.Add(1)
	case status >= 400 && status < 500:
		t.ClientErr4xx.Add(1)
	case status >= 500:
		t.Error5xx.Add(1)
	}

	if !sample {
		return
	}

	ms := float64(latency.Microseconds()) / 1000.0
	evt := RequestEvent{
		ID:        t.seq.Add(1),
		Timestamp: time.Now(),
		Method:    method,
		Path:      path,
		Status:    status,
		LatencyMs: ms,
		ErrorMsg:  errMsg,
		Source:    source,
	}

	t.mu.Lock()
	if len(t.ring) >= t.ringCap {
		copy(t.ring, t.ring[1:])
		t.ring[len(t.ring)-1] = evt
	} else {
		t.ring = append(t.ring, evt)
	}

	if len(t.latencies) >= t.latCap {
		copy(t.latencies, t.latencies[1:])
		t.latencies[len(t.latencies)-1] = ms
	} else {
		t.latencies = append(t.latencies, ms)
	}
	t.mu.Unlock()
}

// UpdateBroker updates broker metadata and consumer offset/lag metrics.
func (t *Tracker) UpdateBroker(stats BrokerStats) {
	t.mu.Lock()
	t.broker = stats
	t.mu.Unlock()
}

// Snapshot builds a point-in-time telemetry view.
func (t *Tracker) Snapshot(pool PoolStats, outboxPending, outboxPublished, outboxDLQ int) TelemetrySnapshot {
	t.mu.RLock()
	recent := make([]RequestEvent, len(t.ring))
	for i := 0; i < len(t.ring); i++ {
		// Return newest first
		recent[i] = t.ring[len(t.ring)-1-i]
	}

	lats := make([]float64, len(t.latencies))
	copy(lats, t.latencies)
	broker := t.broker
	t.mu.RUnlock()

	broker.PendingCount = outboxPending
	broker.PublishedCount = outboxPublished
	broker.DeadLetterCount = outboxDLQ

	p50, p95, p99 := computePercentiles(lats)

	return TelemetrySnapshot{
		Timestamp:     time.Now(),
		TotalRequests: t.TotalRequests.Load(),
		Success2xx:    t.Success2xx.Load(),
		Conflict409:   t.Conflict409.Load(),
		Expired410:    t.Expired410.Load(),
		RateLimit429:  t.RateLimit429.Load(),
		Error5xx:      t.Error5xx.Load(),
		ClientErr4xx:  t.ClientErr4xx.Load(),
		P50Ms:         p50,
		P95Ms:         p95,
		P99Ms:         p99,
		Pool:          pool,
		Broker:        broker,
		RecentEvents:  recent,
	}
}

// PersistedState holds durable telemetry counters and bounded samples stored in ops_telemetry_state.
type PersistedState struct {
	TotalRequests int64          `json:"totalRequests"`
	Success2xx    int64          `json:"success2xx"`
	Conflict409   int64          `json:"conflict409"`
	Expired410    int64          `json:"expired410"`
	RateLimit429  int64          `json:"rateLimit429"`
	Error5xx      int64          `json:"error5xx"`
	ClientErr4xx  int64          `json:"clientErr4xx"`
	Seq           int64          `json:"seq"`
	Latencies     []float64      `json:"latencies,omitempty"`
	RecentEvents  []RequestEvent `json:"recentEvents,omitempty"`
}

// ExportState returns a thread-safe snapshot of counters and bounded buffers for PostgreSQL persistence.
func (t *Tracker) ExportState() PersistedState {
	t.mu.RLock()
	ringCopy := make([]RequestEvent, len(t.ring))
	copy(ringCopy, t.ring)
	latsCopy := make([]float64, len(t.latencies))
	copy(latsCopy, t.latencies)
	t.mu.RUnlock()

	return PersistedState{
		TotalRequests: t.TotalRequests.Load(),
		Success2xx:    t.Success2xx.Load(),
		Conflict409:   t.Conflict409.Load(),
		Expired410:    t.Expired410.Load(),
		RateLimit429:  t.RateLimit429.Load(),
		Error5xx:      t.Error5xx.Load(),
		ClientErr4xx:  t.ClientErr4xx.Load(),
		Seq:           t.seq.Load(),
		Latencies:     latsCopy,
		RecentEvents:  ringCopy,
	}
}

// RestoreState rehydrates counters and bounded buffers after a dyno restart or wake from sleep.
func (t *Tracker) RestoreState(st PersistedState) {
	t.TotalRequests.Store(st.TotalRequests)
	t.Success2xx.Store(st.Success2xx)
	t.Conflict409.Store(st.Conflict409)
	t.Expired410.Store(st.Expired410)
	t.RateLimit429.Store(st.RateLimit429)
	t.Error5xx.Store(st.Error5xx)
	t.ClientErr4xx.Store(st.ClientErr4xx)

	seq := st.Seq
	for _, ev := range st.RecentEvents {
		if ev.ID > seq {
			seq = ev.ID
		}
	}
	if st.TotalRequests > seq {
		seq = st.TotalRequests
	}
	t.seq.Store(seq)

	t.mu.Lock()
	if len(st.RecentEvents) > t.ringCap {
		t.ring = append([]RequestEvent(nil), st.RecentEvents[len(st.RecentEvents)-t.ringCap:]...)
	} else {
		t.ring = append([]RequestEvent(nil), st.RecentEvents...)
	}
	if len(st.Latencies) > t.latCap {
		t.latencies = append([]float64(nil), st.Latencies[len(st.Latencies)-t.latCap:]...)
	} else {
		t.latencies = append([]float64(nil), st.Latencies...)
	}
	t.mu.Unlock()
}

func computePercentiles(samples []float64) (p50, p95, p99 float64) {
	if len(samples) == 0 {
		return 0, 0, 0
	}
	sort.Float64s(samples)
	idx := func(p float64) float64 {
		i := int(float64(len(samples)-1) * p)
		return samples[i]
	}
	return idx(0.50), idx(0.95), idx(0.99)
}
