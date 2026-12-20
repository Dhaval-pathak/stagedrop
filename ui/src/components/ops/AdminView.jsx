import React, { useState, useEffect } from 'react';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { Flame, Square, Trash2, Clock, RefreshCw, TrendingUp } from 'lucide-react';
import { adminAuthHeaders, formatINR } from '../../lib/api';
import CustomSelect from '../common/CustomSelect';

export default function AdminView({ apiBase, catalog, onRefresh, showToast, onUnauthorized }) {
  const queryClient = useQueryClient();

  const [totalCalls, setTotalCalls] = useState(10000);
  const [concurrency, setConcurrency] = useState(150);
  const [targetEventId, setTargetEventId] = useState('evt_diljit_blr');
  const [targetTier, setTargetTier] = useState('VIP');
  const [useRateLimiter, setUseRateLimiter] = useState(true);

  const [priceEventId, setPriceEventId] = useState('evt_diljit_blr');
  const [priceTier, setPriceTier] = useState('VIP');
  const [basePrice, setBasePrice] = useState('4999');
  const [maxPrice, setMaxPrice] = useState('7999');
  const [surgeEnabled, setSurgeEnabled] = useState(true);

  const burstQuery = useQuery({
    queryKey: ['burstStatus'],
    queryFn: async () => {
      const res = await fetch(`${apiBase}/api/admin/burst-test/status`, {
        headers: adminAuthHeaders()
      });
      if (res.status === 401) {
        onUnauthorized?.();
        return null;
      }
      if (!res.ok) return null;
      const st = await res.json();
      return st && st.burstId ? st : null;
    },
    refetchInterval: (query) => (query.state.data?.running ? 350 : 2500)
  });

  useEffect(() => {
    const ev = catalog.find((c) => c.eventId === priceEventId);
    if (!ev) return;
    const tierObj = ev.tiers.find((t) => t.ticket_type === priceTier) || ev.tiers[0];
    if (tierObj) {
      setPriceTier(tierObj.ticket_type);
      setBasePrice(String(Math.round(parseFloat(tierObj.base_price || tierObj.price))));
      setMaxPrice(String(Math.round(parseFloat(tierObj.max_price || tierObj.price))));
      setSurgeEnabled(Boolean(tierObj.surge_enabled));
    }
  }, [priceEventId, priceTier, catalog]);

  const startBurstMutation = useMutation({
    mutationFn: async () => {
      const res = await fetch(`${apiBase}/api/admin/burst-test`, {
        method: 'POST',
        headers: adminAuthHeaders({ 'Content-Type': 'application/json' }),
        body: JSON.stringify({
          totalCalls: Number(totalCalls),
          concurrency: Number(concurrency),
          eventId: targetEventId,
          ticketType: targetTier,
          useRateLimiter
        })
      });
      if (res.status === 401) onUnauthorized?.();
      const data = await res.json().catch(() => ({}));
      if (!res.ok) throw new Error(data.error || 'Could not start burst test');
      return data;
    },
    onSuccess: (data) => {
      queryClient.setQueryData(['burstStatus'], data);
      showToast(`Started ${Number(totalCalls).toLocaleString('en-IN')}-call Go burst!`, 'success');
    },
    onError: (err) => showToast(err.message, 'error')
  });

  const stopBurstMutation = useMutation({
    mutationFn: async () => {
      const res = await fetch(`${apiBase}/api/admin/burst-test/stop`, {
        method: 'POST',
        headers: adminAuthHeaders()
      });
      if (res.status === 401) onUnauthorized?.();
      return res.json();
    },
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['burstStatus'] });
      onRefresh();
    }
  });

  const resetMutation = useMutation({
    mutationFn: async () => {
      const res = await fetch(`${apiBase}/api/admin/reset`, {
        method: 'POST',
        headers: adminAuthHeaders()
      });
      if (res.status === 401) onUnauthorized?.();
      if (!res.ok) throw new Error('Database reset failed');
      return res.json();
    },
    onSuccess: () => {
      showToast('Database reset & all seats restored to AVAILABLE.', 'success');
      onRefresh();
    },
    onError: (err) => showToast(err.message, 'error')
  });

  const sweepMutation = useMutation({
    mutationFn: async () => {
      const res = await fetch(`${apiBase}/api/worker/expire-now`, {
        method: 'POST',
        headers: adminAuthHeaders()
      });
      if (res.status === 401) onUnauthorized?.();
      return res.json();
    },
    onSuccess: (data) => {
      showToast(`Swept ${data.expiredCount || 0} expired hold(s).`, 'info');
      onRefresh();
    }
  });

  const relayMutation = useMutation({
    mutationFn: async () => {
      const res = await fetch(`${apiBase}/api/worker/relay-now`, {
        method: 'POST',
        headers: adminAuthHeaders()
      });
      if (res.status === 401) onUnauthorized?.();
      return res.json();
    },
    onSuccess: (data) => showToast(`Relayed ${data.published || 0} outbox event(s).`, 'success')
  });

  const pricingMutation = useMutation({
    mutationFn: async () => {
      const res = await fetch(`${apiBase}/api/admin/pricing`, {
        method: 'PATCH',
        headers: adminAuthHeaders({ 'Content-Type': 'application/json' }),
        body: JSON.stringify({
          eventId: priceEventId,
          ticketType: priceTier,
          basePrice: parseFloat(basePrice),
          maxPrice: parseFloat(maxPrice),
          surgeEnabled
        })
      });
      if (res.status === 401) onUnauthorized?.();
      const data = await res.json().catch(() => ({}));
      if (!res.ok) throw new Error(data.error || 'Pricing update failed');
      return data;
    },
    onSuccess: () => {
      showToast(`Updated dynamic pricing for ${priceTier}.`, 'success');
      onRefresh();
    },
    onError: (err) => showToast(err.message, 'error')
  });

  const burstStatus = burstQuery.data;
  const targetEvent = catalog.find((c) => c.eventId === targetEventId);
  const targetTiers = targetEvent ? targetEvent.tiers : [];
  const priceEvent = catalog.find((c) => c.eventId === priceEventId);
  const priceTiers = priceEvent ? priceEvent.tiers : [];

  const pct = burstStatus && burstStatus.totalCalls > 0
    ? Math.min(100, Math.round((burstStatus.completed / burstStatus.totalCalls) * 100))
    : 0;

  return (
    <div className="space-y-6">
      <div>
        <h2 className="text-xl font-extrabold">Admin Control Center</h2>
        <p className="text-xs text-[var(--text-secondary)]">
          Run adjustable high-concurrency burst tests (up to 1,00,000 calls), tune dynamic surge rules, and reset system state.
        </p>
      </div>

      {/* Burst Mode Card */}
      <div className="rounded-2xl p-5 bg-[var(--bg-surface)] border border-[var(--border-subtle)] shadow-sm space-y-4">
        <div className="flex flex-wrap items-center justify-between gap-3">
          <div>
            <h3 className="text-base font-extrabold flex items-center gap-2">
              <Flame size={18} className="text-[var(--warning)]" /> Burst Mode Simulator (1 – 1,00,000 Calls)
            </h3>
            <p className="text-xs text-[var(--text-secondary)]">
              Executes inside the Go backend worker pool against live PostgreSQL row locks &amp; Redis rate limiting.
            </p>
          </div>

          <div className="flex flex-wrap gap-1.5">
            {[100, 1000, 10000, 50000, 100000].map((preset) => (
              <button
                key={preset}
                onClick={() => setTotalCalls(preset)}
                className={`px-2.5 py-1 rounded-lg text-[11.5px] font-semibold transition cursor-pointer ${
                  Number(totalCalls) === preset
                    ? 'bg-[var(--accent-soft)] text-[var(--accent-bright)]'
                    : 'bg-[var(--bg-elevated)] text-[var(--text-secondary)] hover:bg-[var(--bg-hover)]'
                }`}
              >
                {preset === 100000 ? '1 Lakh (100k)' : preset.toLocaleString('en-IN')}
              </button>
            ))}
          </div>
        </div>

        <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-3">
          <div>
            <label className="block text-[11px] text-[var(--text-muted)] mb-1">Total Calls (1 – 100,000)</label>
            <input
              type="number"
              min="1"
              max="100000"
              value={totalCalls}
              onChange={(e) => setTotalCalls(e.target.value)}
              className="w-full px-3 py-2 rounded-xl font-mono text-xs bg-[var(--bg-elevated)] text-[var(--text-primary)] border border-[var(--border-subtle)] focus:border-[var(--accent)] outline-none"
            />
          </div>

          <div>
            <label className="block text-[11px] text-[var(--text-muted)] mb-1">Goroutine Concurrency</label>
            <CustomSelect
              ariaLabel="Goroutine Concurrency"
              value={concurrency}
              onChange={(val) => setConcurrency(Number(val))}
              fullWidth
              options={[
                { value: 50, label: '50 goroutines' },
                { value: 100, label: '100 goroutines' },
                { value: 150, label: '150 goroutines' },
                { value: 200, label: '200 goroutines' },
                { value: 400, label: '400 goroutines' }
              ]}
            />
          </div>

          <div>
            <label className="block text-[11px] text-[var(--text-muted)] mb-1">Target Event</label>
            <CustomSelect
              ariaLabel="Target Event"
              value={targetEventId}
              onChange={setTargetEventId}
              fullWidth
              options={catalog.map((ev) => ({ value: ev.eventId, label: ev.title, subtitle: ev.city }))}
            />
          </div>

          <div>
            <label className="block text-[11px] text-[var(--text-muted)] mb-1">Target Tier</label>
            <CustomSelect
              ariaLabel="Target Tier"
              value={targetTier}
              onChange={setTargetTier}
              fullWidth
              options={targetTiers.map((t) => ({
                value: t.ticket_type,
                label: `${t.ticket_type} (${t.remaining_capacity}/${t.total_capacity} left)`
              }))}
            />
          </div>
        </div>

        <div className="flex flex-wrap items-center justify-between gap-3">
          <label className="inline-flex items-center gap-2 text-xs cursor-pointer">
            <input type="checkbox" checked={useRateLimiter} onChange={(e) => setUseRateLimiter(e.target.checked)} />
            Include Redis Rate Limiter (429 Guard — recommended for 1 Lakh burst speed)
          </label>

          {burstStatus?.running ? (
            <button
              onClick={() => stopBurstMutation.mutate()}
              className="inline-flex items-center gap-1.5 px-4 py-2 rounded-xl text-xs font-semibold bg-[var(--danger-soft)] text-[var(--danger)] border border-rose-500/35 cursor-pointer"
            >
              <Square size={14} /> Stop Burst
            </button>
          ) : (
            <button
              onClick={() => startBurstMutation.mutate()}
              disabled={startBurstMutation.isPending}
              className="inline-flex items-center gap-1.5 px-4 py-2 rounded-xl text-xs font-semibold bg-gradient-to-r from-rose-500 to-orange-500 text-white hover:opacity-95 disabled:opacity-45 transition cursor-pointer"
            >
              <Flame size={14} /> Run Burst ({Number(totalCalls).toLocaleString('en-IN')} calls)
            </button>
          )}
        </div>

        {burstStatus && (
          <div className="rounded-xl bg-[var(--bg-elevated)] p-4 space-y-2.5">
            <div className="flex flex-wrap items-center justify-between gap-2 text-xs font-bold">
              <span>
                {burstStatus.running ? 'Burst Running...' : 'Last Burst Result'} · {burstStatus.completed.toLocaleString('en-IN')} / {burstStatus.totalCalls.toLocaleString('en-IN')} ({pct}%)
              </span>
              <span className="font-mono text-[var(--info)]">
                {burstStatus.rps.toFixed(1)} req/s · {burstStatus.elapsedMs}ms
              </span>
            </div>
            <div className="h-2 rounded-full bg-[var(--bg-page)] overflow-hidden">
              <div
                style={{ width: `${pct}%` }}
                className="h-full bg-gradient-to-r from-rose-500 to-amber-500 transition-all duration-200"
              />
            </div>
            <div className="grid grid-cols-2 sm:grid-cols-5 gap-2 text-center pt-1">
              <div><div className="font-mono font-extrabold text-[var(--success)]">{burstStatus.created201}</div><div className="text-[11px] text-[var(--text-muted)]">201 Created</div></div>
              <div><div className="font-mono font-extrabold text-[var(--warning)]">{burstStatus.conflict409.toLocaleString('en-IN')}</div><div className="text-[11px] text-[var(--text-muted)]">409 Sold Out</div></div>
              <div><div className="font-mono font-extrabold text-[var(--accent-bright)]">{burstStatus.rateLimited429.toLocaleString('en-IN')}</div><div className="text-[11px] text-[var(--text-muted)]">429 Limited</div></div>
              <div><div className="font-mono font-extrabold text-[var(--danger)]">{burstStatus.errors5xx}</div><div className="text-[11px] text-[var(--text-muted)]">5xx Errors</div></div>
              <div><div className="font-mono font-extrabold text-[var(--info)]">{burstStatus.p95Ms.toFixed(1)}ms</div><div className="text-[11px] text-[var(--text-muted)]">p95 Latency</div></div>
            </div>
          </div>
        )}
      </div>

      {/* Pricing Rules & System Maintenance */}
      <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
        <form
          onSubmit={(e) => {
            e.preventDefault();
            pricingMutation.mutate();
          }}
          className="rounded-2xl p-5 bg-[var(--bg-surface)] border border-[var(--border-subtle)] shadow-sm space-y-3"
        >
          <h3 className="text-sm font-extrabold flex items-center gap-1.5">
            <TrendingUp size={16} className="text-[var(--accent-bright)]" /> Dynamic Surge Pricing Rules
          </h3>
          <div className="grid grid-cols-1 sm:grid-cols-2 gap-2.5">
            <CustomSelect
              ariaLabel="Pricing Event"
              value={priceEventId}
              onChange={setPriceEventId}
              fullWidth
              options={catalog.map((ev) => ({ value: ev.eventId, label: ev.title }))}
            />
            <CustomSelect
              ariaLabel="Pricing Tier"
              value={priceTier}
              onChange={setPriceTier}
              fullWidth
              options={priceTiers.map((t) => ({
                value: t.ticket_type,
                label: `${t.ticket_type} (Now ${formatINR(t.price)})`
              }))}
            />
          </div>
          <div className="grid grid-cols-2 gap-2.5">
            <div>
              <label className="block text-[11px] text-[var(--text-muted)] mb-1">Base Price (₹)</label>
              <input
                type="number"
                value={basePrice}
                onChange={(e) => setBasePrice(e.target.value)}
                className="w-full px-3 py-2 rounded-xl font-mono text-xs bg-[var(--bg-elevated)] text-[var(--text-primary)] border border-[var(--border-subtle)] outline-none"
              />
            </div>
            <div>
              <label className="block text-[11px] text-[var(--text-muted)] mb-1">Max Surge Cap (₹)</label>
              <input
                type="number"
                value={maxPrice}
                onChange={(e) => setMaxPrice(e.target.value)}
                className="w-full px-3 py-2 rounded-xl font-mono text-xs bg-[var(--bg-elevated)] text-[var(--text-primary)] border border-[var(--border-subtle)] outline-none"
              />
            </div>
          </div>
          <label className="inline-flex items-center gap-2 text-xs cursor-pointer">
            <input type="checkbox" checked={surgeEnabled} onChange={(e) => setSurgeEnabled(e.target.checked)} />
            Enable Automatic Demand Surge (+15% / +35% / +60%)
          </label>
          <button
            type="submit"
            disabled={pricingMutation.isPending}
            className="w-full py-2.5 rounded-xl text-xs font-semibold bg-gradient-to-r from-rose-500 to-orange-500 text-white hover:opacity-95 disabled:opacity-45 transition cursor-pointer"
          >
            Save Pricing Rule
          </button>
        </form>

        <div className="rounded-2xl p-5 bg-[var(--bg-surface)] border border-[var(--border-subtle)] shadow-sm flex flex-col gap-3">
          <h3 className="text-sm font-extrabold">Database &amp; Worker Controls</h3>
          <p className="text-xs text-[var(--text-secondary)]">
            Manage expired 5-minute holds, flush pending transactional outbox batches, or reset all 50 events &amp; seat maps cleanly.
          </p>
          <div className="mt-auto space-y-2.5">
            <button
              onClick={() => sweepMutation.mutate()}
              disabled={sweepMutation.isPending}
              className="w-full inline-flex items-center justify-center gap-2 py-2.5 rounded-xl text-xs font-semibold bg-[var(--bg-elevated)] border border-[var(--border-subtle)] hover:bg-[var(--bg-hover)] transition cursor-pointer"
            >
              <Clock size={14} /> Sweep Expired Holds Now
            </button>
            <button
              onClick={() => relayMutation.mutate()}
              disabled={relayMutation.isPending}
              className="w-full inline-flex items-center justify-center gap-2 py-2.5 rounded-xl text-xs font-semibold bg-[var(--bg-elevated)] border border-[var(--border-subtle)] hover:bg-[var(--bg-hover)] transition cursor-pointer"
            >
              <RefreshCw size={14} /> Relay Outbox Batch Now
            </button>
            <button
              onClick={() => {
                if (window.confirm('Reset database? This clears all holds, seats, orders, and outbox rows.')) {
                  resetMutation.mutate();
                }
              }}
              disabled={resetMutation.isPending}
              className="w-full inline-flex items-center justify-center gap-2 py-2.5 rounded-xl text-xs font-semibold bg-[var(--danger-soft)] text-[var(--danger)] border border-rose-500/35 hover:opacity-90 transition cursor-pointer"
            >
              <Trash2 size={14} /> Reset Database &amp; Restore All Seats
            </button>
          </div>
        </div>
      </div>
    </div>
  );
}
