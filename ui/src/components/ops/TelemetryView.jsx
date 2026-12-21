import React, { useState, useEffect, useRef } from 'react';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { Activity, Database, Radio, RefreshCw } from 'lucide-react';
import { adminAuthHeaders } from '../../lib/api';

export default function TelemetryView({ apiBase, showToast, isAdmin = false }) {
  const queryClient = useQueryClient();
  const [filter, setFilter] = useState('all');
  const [rpsHistory, setRpsHistory] = useState([]);
  const prevTotalRef = useRef(null);

  const telemetryQuery = useQuery({
    queryKey: ['telemetry'],
    queryFn: async () => {
      const res = await fetch(`${apiBase}/api/ops/telemetry`);
      if (!res.ok) throw new Error('Telemetry fetch failed');
      return res.json();
    }
  });

  const outboxQuery = useQuery({
    queryKey: ['outboxFeed'],
    queryFn: async () => {
      const res = await fetch(`${apiBase}/api/ops/outbox?limit=6`);
      if (!res.ok) return [];
      return res.json();
    },
    refetchInterval: 4000
  });

  useEffect(() => {
    let es;
    try {
      es = new EventSource(`${apiBase}/api/ops/stream`);
      es.onmessage = (ev) => {
        try {
          const snap = JSON.parse(ev.data);
          queryClient.setQueryData(['telemetry'], snap);
          if (prevTotalRef.current !== null) {
            const delta = Math.max(0, snap.totalRequests - prevTotalRef.current);
            setRpsHistory((prev) => [...prev.slice(-29), delta]);
          }
          prevTotalRef.current = snap.totalRequests;
        } catch {
          // ignore malformed SSE event
        }
      };
    } catch {
      // ignore
    }
    return () => {
      if (es) es.close();
    };
  }, [apiBase, queryClient]);

  const relayMutation = useMutation({
    mutationFn: async () => {
      const res = await fetch(`${apiBase}/api/worker/relay-now`, {
        method: 'POST',
        headers: adminAuthHeaders()
      });
      const data = await res.json().catch(() => ({}));
      if (!res.ok) throw new Error(data.error || `HTTP ${res.status}`);
      return data;
    },
    onSuccess: (data) => {
      showToast(`Relayed ${data.published || 0} outbox event(s) (retried: ${data.retried || 0})`, 'success');
      queryClient.invalidateQueries({ queryKey: ['telemetry'] });
    },
    onError: (err) => showToast(`Relay error: ${err.message}`, 'error')
  });

  if (telemetryQuery.isPending || !telemetryQuery.data) {
    return (
      <div className="space-y-4 animate-pulse">
        <div className="h-24 rounded-2xl bg-[var(--bg-surface)] border border-[var(--border-subtle)]" />
        <div className="h-44 rounded-2xl bg-[var(--bg-surface)] border border-[var(--border-subtle)]" />
      </div>
    );
  }

  const snap = telemetryQuery.data;
  const events = (snap.recentEvents || []).filter((e) => {
    if (filter === 'errors') return e.status >= 400;
    if (filter === 'ratelimit') return e.status === 429;
    return true;
  });

  const kpis = [
    { label: 'Total Requests', val: snap.totalRequests, cls: 'text-[var(--text-primary)]' },
    { label: '2xx Success', val: snap.success2xx, cls: 'text-[var(--success)]' },
    { label: '409 Sold Out', val: snap.conflict409, cls: 'text-[var(--warning)]' },
    { label: '429 Rate Limited', val: snap.rateLimit429, cls: 'text-[var(--accent-bright)]' },
    { label: '5xx / DB Errors', val: snap.error5xx, cls: 'text-[var(--danger)]' },
    { label: 'p95 Latency', val: `${(snap.p95Ms || 0).toFixed(1)} ms`, cls: 'text-[var(--info)]' }
  ];

  const totalDenom = Math.max(1, snap.success2xx + snap.conflict409 + snap.rateLimit429 + snap.error5xx);
  const pct2xx = (snap.success2xx / totalDenom) * 100;
  const pct409 = (snap.conflict409 / totalDenom) * 100;
  const pct429 = (snap.rateLimit429 / totalDenom) * 100;
  const pct5xx = (snap.error5xx / totalDenom) * 100;

  const statusPillClass = (code) => {
    if (code >= 500) return 'bg-[var(--danger-soft)] text-[var(--danger)]';
    if (code === 429) return 'bg-[var(--accent-soft)] text-[var(--accent-bright)]';
    if (code >= 400) return 'bg-[var(--warning-soft)] text-[var(--warning)]';
    return 'bg-[var(--success-soft)] text-[var(--success)]';
  };

  return (
    <div className="animate-page-enter space-y-4 sm:space-y-5">
      {/* Header + Action */}
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h2 className="text-lg sm:text-xl font-extrabold flex items-center gap-2">
            <Activity size={20} className="text-[var(--accent-bright)]" /> Live Ops Metrics
          </h2>
          <p className="text-xs text-[var(--text-secondary)]">
            Real-time Go counters, 30s RPS sparkline, pgxpool &amp; broker health via SSE.
          </p>
        </div>
        {isAdmin && (
          <button
            onClick={() => relayMutation.mutate()}
            disabled={relayMutation.isPending}
            className="inline-flex items-center gap-1.5 px-3.5 py-2 rounded-xl text-xs font-semibold bg-[var(--bg-elevated)] border border-[var(--border-subtle)] hover:bg-[var(--bg-hover)] active:scale-95 transition cursor-pointer"
          >
            <RefreshCw size={14} className={relayMutation.isPending ? 'animate-spin' : ''} /> Relay Outbox Now
          </button>
        )}
      </div>

      {/* Mobile Profound Live Cockpit Card (sm:hidden) */}
      <div className="sm:hidden rounded-2xl p-4 bg-gradient-to-br from-rose-500/10 via-[var(--bg-surface)] to-sky-500/10 border border-[var(--border-strong)] space-y-3 shadow-sm">
        <div className="flex items-center justify-between gap-2">
          <div className="inline-flex items-center gap-2 text-xs font-extrabold">
            <span className="w-2 h-2 rounded-full bg-sky-400 animate-pulse" />
            <span>SSE Stream Live</span>
          </div>
          <span className="px-2.5 py-0.5 rounded-full text-[10px] font-mono font-bold uppercase bg-[var(--info-soft)] text-[var(--info)]">
            Broker: {snap.broker?.activeBroker || 'redis'}
          </span>
        </div>

        <div className="grid grid-cols-3 gap-2 text-center">
          <div className="rounded-xl p-2 bg-[var(--bg-elevated)]/80 border border-[var(--border-subtle)]">
            <div className="text-[10px] text-[var(--text-muted)] font-semibold">LIVE RPS</div>
            <div className="font-mono text-base font-extrabold text-[var(--info)]">
              {rpsHistory.length > 0 ? rpsHistory[rpsHistory.length - 1] : 0}
            </div>
          </div>
          <div className="rounded-xl p-2 bg-[var(--bg-elevated)]/80 border border-[var(--border-subtle)]">
            <div className="text-[10px] text-[var(--text-muted)] font-semibold">p95</div>
            <div className="font-mono text-base font-extrabold text-[var(--warning)]">
              {(snap.p95Ms || 0).toFixed(1)}ms
            </div>
          </div>
          <div className="rounded-xl p-2 bg-[var(--bg-elevated)]/80 border border-[var(--border-subtle)]">
            <div className="text-[10px] text-[var(--text-muted)] font-semibold">POOL</div>
            <div className="font-mono text-base font-extrabold">
              {snap.pool?.acquiredConns ?? 0}/{snap.pool?.maxConns ?? 40}
            </div>
          </div>
        </div>
      </div>

      {/* KPI Grid */}
      <div className="grid grid-cols-2 sm:grid-cols-3 lg:grid-cols-6 gap-2.5 sm:gap-3">
        {kpis.map((k) => (
          <div key={k.label} className="rounded-2xl p-3.5 sm:p-4 bg-[var(--bg-surface)] border border-[var(--border-subtle)] shadow-sm">
            <div className="text-[11px] font-semibold text-[var(--text-muted)]">{k.label}</div>
            <div className={`font-mono text-lg sm:text-xl font-extrabold mt-1 ${k.cls}`}>{k.val}</div>
          </div>
        ))}
      </div>

      {/* Sparkline + Status Ratio Bar */}
      <div className="rounded-2xl p-4 bg-[var(--bg-surface)] border border-[var(--border-subtle)] shadow-sm grid grid-cols-1 md:grid-cols-2 gap-5 items-center">
        <div className="space-y-2">
          <div className="flex items-center justify-between text-xs font-bold">
            <span>Live Throughput (req/s · last 30s)</span>
            <span className="font-mono text-[var(--info)]">
              {rpsHistory.length > 0 ? `${rpsHistory[rpsHistory.length - 1]} req/s` : '0 req/s'}
            </span>
          </div>
          <Sparkline samples={rpsHistory} />
        </div>

        <div className="space-y-2.5">
          <div className="flex items-center justify-between text-xs font-bold">
            <span>Response Status Breakdown</span>
            <span className="font-mono text-[var(--text-muted)]">{snap.totalRequests} total</span>
          </div>
          <div className="h-3 rounded-full overflow-hidden bg-[var(--bg-elevated)] flex">
            <div style={{ width: `${pct2xx}%` }} className="bg-sky-500 transition-all" title={`2xx: ${snap.success2xx}`} />
            <div style={{ width: `${pct409}%` }} className="bg-amber-500 transition-all" title={`409: ${snap.conflict409}`} />
            <div style={{ width: `${pct429}%` }} className="bg-orange-500 transition-all" title={`429: ${snap.rateLimit429}`} />
            <div style={{ width: `${pct5xx}%` }} className="bg-rose-500 transition-all" title={`5xx: ${snap.error5xx}`} />
          </div>
          <div className="flex flex-wrap gap-4 text-[11px] text-[var(--text-secondary)]">
            <span className="inline-flex items-center gap-1.5"><span className="w-2 h-2 rounded-full bg-sky-500" /> 2xx ({pct2xx.toFixed(0)}%)</span>
            <span className="inline-flex items-center gap-1.5"><span className="w-2 h-2 rounded-full bg-amber-500" /> 409 ({pct409.toFixed(0)}%)</span>
            <span className="inline-flex items-center gap-1.5"><span className="w-2 h-2 rounded-full bg-orange-500" /> 429 ({pct429.toFixed(0)}%)</span>
            <span className="inline-flex items-center gap-1.5"><span className="w-2 h-2 rounded-full bg-rose-500" /> 5xx ({pct5xx.toFixed(0)}%)</span>
          </div>
        </div>
      </div>

      {/* Broker & Pool Row */}
      <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
        <div className="rounded-2xl p-4 bg-[var(--bg-surface)] border border-[var(--border-subtle)] space-y-3 shadow-sm">
          <div className="flex items-center justify-between">
            <span className="font-bold text-sm inline-flex items-center gap-1.5">
              <Radio size={15} className="text-[var(--success)]" /> Event Broker &amp; Outbox
            </span>
            <span className="px-2.5 py-0.5 rounded-full text-[11px] font-bold uppercase bg-[var(--info-soft)] text-[var(--info)]">
              {snap.broker?.activeBroker || 'redis'}
            </span>
          </div>
          <div className="font-mono text-xs text-[var(--text-secondary)]">
            Target: {snap.broker?.topicOrStream || 'flashsale:events'}
          </div>
          <div className="grid grid-cols-3 gap-2 text-center">
            <div className="bg-[var(--bg-elevated)] p-2.5 rounded-xl">
              <div className="font-mono font-extrabold text-base text-[var(--warning)]">{snap.broker?.pendingCount ?? 0}</div>
              <div className="text-[11px] text-[var(--text-muted)]">PENDING</div>
            </div>
            <div className="bg-[var(--bg-elevated)] p-2.5 rounded-xl">
              <div className="font-mono font-extrabold text-base text-[var(--success)]">{snap.broker?.publishedCount ?? 0}</div>
              <div className="text-[11px] text-[var(--text-muted)]">PUBLISHED</div>
            </div>
            <div className="bg-[var(--bg-elevated)] p-2.5 rounded-xl">
              <div className="font-mono font-extrabold text-base text-[var(--danger)]">{snap.broker?.deadLetterCount ?? 0}</div>
              <div className="text-[11px] text-[var(--text-muted)]">DEAD LETTER</div>
            </div>
          </div>
          {(outboxQuery.data || []).length > 0 && (
            <div className="pt-2 border-t border-[var(--border-subtle)] space-y-1.5">
              <div className="text-[10.5px] font-bold uppercase tracking-wider text-[var(--text-muted)]">
                Recent Outbox Domain Events
              </div>
              <div className="space-y-1 max-h-24 overflow-y-auto">
                {outboxQuery.data.map((ob) => (
                  <div key={ob.id} className="flex items-center justify-between gap-2 text-[11px] font-mono">
                    <span className="truncate text-[var(--text-secondary)]">
                      {ob.event_type} · {ob.aggregate_id}
                    </span>
                    <span
                      className={`px-1.5 py-0.5 rounded text-[9.5px] font-bold shrink-0 ${
                        ob.status === 'PUBLISHED'
                          ? 'bg-[var(--success-soft)] text-[var(--success)]'
                          : ob.status === 'DEAD_LETTER'
                          ? 'bg-[var(--danger-soft)] text-[var(--danger)]'
                          : 'bg-[var(--warning-soft)] text-[var(--warning)]'
                      }`}
                    >
                      {ob.status}
                    </span>
                  </div>
                ))}
              </div>
            </div>
          )}
        </div>

        <div className="rounded-2xl p-4 bg-[var(--bg-surface)] border border-[var(--border-subtle)] space-y-3 shadow-sm">
          <div className="flex items-center justify-between">
            <span className="font-bold text-sm inline-flex items-center gap-1.5">
              <Database size={15} className="text-[var(--accent-bright)]" /> PostgreSQL Pool &amp; Latency
            </span>
            <span className="font-mono text-xs text-[var(--text-muted)]">Max {snap.pool?.maxConns ?? 40} conns</span>
          </div>
          <div className="grid grid-cols-3 gap-2 text-center">
            <div className="bg-[var(--bg-elevated)] p-2.5 rounded-xl">
              <div className="font-mono font-extrabold text-base">{snap.pool?.acquiredConns ?? 0}</div>
              <div className="text-[11px] text-[var(--text-muted)]">ACTIVE</div>
            </div>
            <div className="bg-[var(--bg-elevated)] p-2.5 rounded-xl">
              <div className="font-mono font-extrabold text-base text-[var(--info)]">{snap.pool?.idleConns ?? 0}</div>
              <div className="text-[11px] text-[var(--text-muted)]">IDLE</div>
            </div>
            <div className="bg-[var(--bg-elevated)] p-2.5 rounded-xl">
              <div className="font-mono font-extrabold text-base text-[var(--accent-bright)]">{(snap.p99Ms || 0).toFixed(1)}ms</div>
              <div className="text-[11px] text-[var(--text-muted)]">p99</div>
            </div>
          </div>
          <div className="text-xs text-[var(--text-secondary)]">
            p50: <b>{(snap.p50Ms || 0).toFixed(2)} ms</b> · p95: <b>{(snap.p95Ms || 0).toFixed(2)} ms</b>
          </div>
        </div>
      </div>

      {/* Live Request & Error Tail */}
      <div className="rounded-2xl p-4 bg-[var(--bg-surface)] border border-[var(--border-subtle)] space-y-3 shadow-sm">
        <div className="flex flex-wrap items-center justify-between gap-2">
          <div className="font-bold text-sm">Recent Requests &amp; Error Stream</div>
          <div className="flex gap-1.5">
            {[
              { id: 'all', label: 'All Events' },
              { id: 'errors', label: 'Errors (4xx/5xx)' },
              { id: 'ratelimit', label: 'Rate Limits (429)' }
            ].map((f) => (
              <button
                key={f.id}
                onClick={() => setFilter(f.id)}
                className={`px-2.5 py-1 rounded-lg text-xs font-semibold transition cursor-pointer ${
                  filter === f.id
                    ? 'bg-[var(--accent-soft)] text-[var(--accent-bright)]'
                    : 'bg-[var(--bg-elevated)] text-[var(--text-secondary)]'
                }`}
              >
                {f.label}
              </button>
            ))}
          </div>
        </div>

        {/* Mobile Request & Error Stream Cards (zero horizontal overflow on 390px) */}
        <div className="sm:hidden space-y-2">
          {events.length === 0 ? (
            <div className="py-5 text-center text-xs text-[var(--text-muted)]">
              No matching events captured yet.
            </div>
          ) : (
            events.slice(0, 20).map((ev) => (
              <div
                key={ev.id}
                className="rounded-xl p-3 bg-[var(--bg-elevated)]/65 border border-[var(--border-subtle)] space-y-1.5"
              >
                <div className="flex items-center justify-between gap-2">
                  <div className="flex items-center gap-1.5 min-w-0">
                    <span className={`px-2 py-0.5 rounded-full font-mono text-[10px] font-bold shrink-0 ${statusPillClass(ev.status)}`}>
                      {ev.status}
                    </span>
                    <span className="font-mono text-[11px] font-bold truncate">
                      {ev.method} {ev.path}
                    </span>
                  </div>
                  <span className="font-mono text-[11px] font-bold text-[var(--info)] shrink-0">
                    {ev.latencyMs.toFixed(1)}ms
                  </span>
                </div>
                <div className="flex items-center justify-between gap-2 text-[10px] text-[var(--text-muted)]">
                  <span className="font-mono">{new Date(ev.timestamp).toLocaleTimeString()} · {ev.source}</span>
                  <span className={ev.errorMsg || ev.error ? 'text-[var(--danger)] font-semibold truncate' : 'truncate'}>
                    {ev.errorMsg || ev.error || 'OK'}
                  </span>
                </div>
              </div>
            ))
          )}
        </div>

        {/* Desktop Full Telemetry Table */}
        <div className="hidden sm:block overflow-x-auto">
          <table className="w-full text-left border-collapse text-xs">
            <thead>
              <tr className="text-[var(--text-muted)] border-b border-[var(--border-subtle)]">
                <th className="py-2 px-1.5">Time</th>
                <th className="py-2 px-1.5">Source</th>
                <th className="py-2 px-1.5">Endpoint</th>
                <th className="py-2 px-1.5">Status</th>
                <th className="py-2 px-1.5">Latency</th>
                <th className="py-2 px-1.5">Details</th>
              </tr>
            </thead>
            <tbody>
              {events.length === 0 ? (
                <tr>
                  <td colSpan={6} className="py-5 text-center text-[var(--text-muted)]">
                    No matching events captured yet.
                  </td>
                </tr>
              ) : (
                events.slice(0, 35).map((ev) => (
                  <tr key={ev.id} className="border-b border-[var(--border-subtle)]">
                    <td className="py-2 px-1.5 font-mono text-[var(--text-muted)]">
                      {new Date(ev.timestamp).toLocaleTimeString()}
                    </td>
                    <td className="py-2 px-1.5">
                      <span className="px-2 py-0.5 rounded-full text-[11px] font-semibold bg-[var(--bg-elevated)] text-[var(--text-secondary)]">
                        {ev.source}
                      </span>
                    </td>
                    <td className="py-2 px-1.5 font-mono">
                      <b>{ev.method}</b> {ev.path}
                    </td>
                    <td className="py-2 px-1.5">
                      <span className={`px-2 py-0.5 rounded-full font-mono text-[11px] font-bold ${statusPillClass(ev.status)}`}>
                        {ev.status}
                      </span>
                    </td>
                    <td className="py-2 px-1.5 font-mono text-[var(--info)]">{ev.latencyMs.toFixed(2)}ms</td>
                    <td className={`py-2 px-1.5 ${ev.errorMsg || ev.error ? 'text-[var(--danger)]' : 'text-[var(--text-muted)]'}`}>
                      {ev.errorMsg || ev.error || 'OK'}
                    </td>
                  </tr>
                ))
              )}
            </tbody>
          </table>
        </div>
      </div>
    </div>
  );
}

function Sparkline({ samples }) {
  const data = samples.length > 1 ? samples : [0, 0];
  const maxVal = Math.max(1, ...data);
  const w = 320;
  const h = 44;
  const pts = data
    .map((v, i) => {
      const x = (i / Math.max(1, data.length - 1)) * w;
      const y = h - 4 - (v / maxVal) * (h - 8);
      return `${x.toFixed(1)},${y.toFixed(1)}`;
    })
    .join(' ');

  return (
    <svg viewBox={`0 0 ${w} ${h}`} className="w-full h-11 rounded-lg bg-[var(--bg-elevated)] p-1">
      <polyline fill="none" stroke="var(--info)" strokeWidth="2" strokeLinejoin="round" strokeLinecap="round" points={pts} />
    </svg>
  );
}
