package ops

import (
	"encoding/json"
	"testing"
	"time"
)

func TestTracker_ExportAndRestoreState(t *testing.T) {
	tr := NewTracker(BrokerStats{ActiveBroker: "redis", TopicOrStream: "flashsale:events"})
	tr.Record("POST", "/api/reserve", 201, 4*time.Millisecond, "usr_alice", "", "http")
	tr.Record("POST", "/api/reserve", 409, 9*time.Millisecond, "usr_bob", "sold out", "burst")
	tr.Record("POST", "/api/reserve", 429, 2*time.Millisecond, "usr_charlie", "rate limited", "burst")

	raw, err := json.Marshal(tr.ExportState())
	if err != nil {
		t.Fatalf("marshal telemetry state: %v", err)
	}

	var decoded PersistedState
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatalf("unmarshal telemetry state: %v", err)
	}

	restored := NewTracker(BrokerStats{ActiveBroker: "redis", TopicOrStream: "flashsale:events"})
	restored.RestoreState(decoded)

	snap := restored.Snapshot(PoolStats{MaxConns: 12}, 0, 0, 0)
	if snap.TotalRequests != 3 || snap.Success2xx != 1 || snap.Conflict409 != 1 || snap.RateLimit429 != 1 {
		t.Fatalf("unexpected restored counters: %+v", snap)
	}
	if len(snap.RecentEvents) != 3 {
		t.Fatalf("expected 3 recent events, got %d", len(snap.RecentEvents))
	}
	if snap.RecentEvents[0].Status != 429 || snap.RecentEvents[2].Status != 201 {
		t.Fatalf("expected newest-first recent events after restore, got %+v", snap.RecentEvents)
	}
	if snap.P95Ms <= 0 {
		t.Fatalf("expected non-zero P95 latency after restore, got %.2f", snap.P95Ms)
	}
}
