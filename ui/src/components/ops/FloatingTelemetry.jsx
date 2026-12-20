import React, { useState } from 'react';
import {
  Activity,
  Cpu,
  Database,
  Layers,
  Lock,
  Radio,
  ShieldAlert,
  X,
  Zap
} from 'lucide-react';
import TelemetryView from './TelemetryView';

export function ArchitectureOverview({ isAdmin }) {
  const architecturePillars = [
    {
      icon: Lock,
      title: 'Pessimistic Seat Row Locks',
      desc: 'PostgreSQL SELECT ... FOR UPDATE locks individual seats inside ACID transactions, preventing double-booking even under 100K burst load.'
    },
    {
      icon: ShieldAlert,
      title: 'Redis Sliding-Window Limiter',
      desc: 'Per-buyer token window bursts return HTTP 429 cleanly before traffic ever reaches Postgres connection pools.'
    },
    {
      icon: Layers,
      title: 'Transactional Outbox + Relay',
      desc: 'Reservation & payment state commits atomically alongside outbox_events rows, relayed asynchronously with exponential backoff to Kafka / Redis Streams.'
    },
    {
      icon: Zap,
      title: 'Dynamic Demand Pricing & 5m TTL',
      desc: 'Remaining inventory ratios dynamically adjust surge multipliers, while a background sweeper releases expired 5-minute holds back into pool.'
    }
  ];

  const endpoints = [
    'GET /health',
    'GET /api/catalog',
    'GET /api/events/:id/seats?showtimeId=...',
    'POST /api/reserve',
    'POST /api/checkout/:reservationId',
    'GET /api/ops/telemetry · SSE /api/ops/stream'
  ];

  return (
    <div className="animate-page-enter space-y-5">
      <div className="rounded-2xl p-4 sm:p-5 bg-gradient-to-br from-rose-500/10 via-amber-500/5 to-transparent border border-[var(--border-subtle)] space-y-2">
        <div className="text-[11px] font-bold uppercase tracking-wider text-[var(--accent-bright)]">
          Go + PostgreSQL + Redis + Kafka / Streams
        </div>
        <h3 className="text-base sm:text-lg font-extrabold tracking-tight">
          Zero-Oversell Ticketing Engine across 50 Live Events
        </h3>
        <p className="text-xs text-[var(--text-secondary)] leading-relaxed">
          Every event showtime carries isolated seat rows (<code className="font-mono">THEATER</code> grids &amp; <code className="font-mono">STADIUM_CENTER</code> circular bowls) protected by database row-level locking, sliding-window rate limits, idempotency keys, and an asynchronous outbox relay.
        </p>
      </div>

      <div className="grid grid-cols-1 sm:grid-cols-2 gap-3.5">
        {architecturePillars.map((p) => {
          const Icon = p.icon;
          return (
            <div
              key={p.title}
              className="rounded-2xl p-4 bg-[var(--bg-elevated)]/60 border border-[var(--border-subtle)] space-y-2"
            >
              <div className="flex items-center gap-2 text-xs font-extrabold text-[var(--text-primary)]">
                <Icon size={15} className="text-[var(--warning)] shrink-0" />
                <span>{p.title}</span>
              </div>
              <p className="text-[11px] text-[var(--text-secondary)] leading-relaxed">{p.desc}</p>
            </div>
          );
        })}
      </div>

      <div className="rounded-2xl p-4 bg-[var(--bg-elevated)]/50 border border-[var(--border-subtle)] space-y-2.5">
        <div className="text-xs font-extrabold">Core Go HTTP API Routes</div>
        <div className="grid grid-cols-1 sm:grid-cols-2 gap-1.5 font-mono text-[11px]">
          {endpoints.map((ep) => (
            <div
              key={ep}
              className="px-2.5 py-1.5 rounded-lg bg-[var(--bg-surface)] border border-[var(--border-subtle)] text-[var(--info)] truncate"
            >
              {ep}
            </div>
          ))}
        </div>
        <div className="text-[11px] text-[var(--text-muted)] pt-1">
          Admin Session: <b className="text-[var(--text-primary)]">{isAdmin ? 'Authenticated (Bearer JWT/HMAC)' : 'Locked (select Admin in Profile menu)'}</b>
        </div>
      </div>
    </div>
  );
}

export default function FloatingTelemetry({ apiBase, apiOnline, isAdmin, showToast }) {
  const [open, setOpen] = useState(false);
  // Default to Live Metrics first when opening Telemetry
  const [drawerTab, setDrawerTab] = useState('live');

  return (
    <>
      {/* Desktop Floating Bottom-Right FAB (hidden on mobile where Telemetry lives in MobileBottomNav) */}
      <button
        type="button"
        onClick={() => {
          setDrawerTab('live');
          setOpen(true);
        }}
        aria-label="Open Live Telemetry and Project Architecture"
        className="hidden sm:inline-flex fixed bottom-6 right-6 z-40 px-3.5 py-2.5 rounded-full bg-[var(--bg-surface)]/95 backdrop-blur-xl border border-[var(--border-strong)] shadow-[0_10px_30px_rgba(0,0,0,0.32)] hover:border-[var(--accent)] items-center gap-2 text-xs font-bold text-[var(--text-primary)] transition-all active:scale-95 cursor-pointer group"
      >
        <span
          className={`w-2 h-2 rounded-full ${
            apiOnline ? 'bg-sky-400 animate-pulse' : 'bg-rose-500'
          }`}
        />
        <Activity size={15} className="text-[var(--accent-bright)] group-hover:scale-110 transition-transform" />
        <span>Telemetry</span>
      </button>

      {/* Slide-Over Live Telemetry & Architecture Drawer */}
      {open && (
        <div
          className="animate-backdrop-in fixed inset-0 z-50 bg-black/70 backdrop-blur-sm flex justify-end"
          onClick={() => setOpen(false)}
        >
          <aside
            className="animate-drawer-right w-full max-w-3xl h-full bg-[var(--bg-surface)] border-l border-[var(--border-subtle)] shadow-2xl flex flex-col overflow-hidden"
            onClick={(e) => e.stopPropagation()}
          >
            {/* Header */}
            <div className="px-4 sm:px-6 py-4 border-b border-[var(--border-subtle)] flex items-center justify-between gap-3 shrink-0">
              <div className="flex items-center gap-2.5 min-w-0">
                <div className="w-9 h-9 rounded-xl bg-gradient-to-br from-rose-500 to-orange-500 text-white flex items-center justify-center shrink-0">
                  <Cpu size={18} />
                </div>
                <div className="min-w-0">
                  <div className="flex items-center gap-2 flex-wrap">
                    <h2 className="text-sm sm:text-base font-extrabold tracking-tight">StageDrop Telemetry &amp; Architecture</h2>
                    <span className="px-2 py-0.5 rounded-full text-[10px] font-mono font-bold uppercase bg-[var(--bg-elevated)] border border-[var(--border-subtle)] text-[var(--text-secondary)]">
                      {isAdmin ? 'admin' : 'live'}
                    </span>
                  </div>
                  <p className="text-[11px] text-[var(--text-secondary)] truncate">
                    Live SSE Go counters, pgxpool stats, and outbox throughput
                  </p>
                </div>
              </div>

              <button
                type="button"
                onClick={() => setOpen(false)}
                aria-label="Close telemetry drawer"
                className="w-8 h-8 rounded-full flex items-center justify-center bg-[var(--bg-elevated)] border border-[var(--border-subtle)] text-[var(--text-secondary)] hover:text-[var(--text-primary)] active:scale-95 transition cursor-pointer shrink-0"
              >
                <X size={16} />
              </button>
            </div>

            {/* Sub-Tabs: Live Metrics first by default */}
            <div className="px-4 sm:px-6 py-2.5 border-b border-[var(--border-subtle)] bg-[var(--bg-elevated)]/40 flex items-center gap-2 shrink-0">
              <button
                type="button"
                onClick={() => setDrawerTab('live')}
                className={`inline-flex items-center gap-1.5 px-3.5 py-1.5 rounded-xl text-xs font-bold border transition-all active:scale-[0.97] cursor-pointer ${
                  drawerTab === 'live'
                    ? 'bg-[var(--accent-soft)] text-[var(--accent-bright)] border-rose-500/35'
                    : 'bg-transparent text-[var(--text-secondary)] border-transparent hover:bg-[var(--bg-elevated)]'
                }`}
              >
                <Radio size={13} /> Live Metrics
              </button>
              <button
                type="button"
                onClick={() => setDrawerTab('architecture')}
                className={`inline-flex items-center gap-1.5 px-3.5 py-1.5 rounded-xl text-xs font-bold border transition-all active:scale-[0.97] cursor-pointer ${
                  drawerTab === 'architecture'
                    ? 'bg-[var(--accent-soft)] text-[var(--accent-bright)] border-rose-500/35'
                    : 'bg-transparent text-[var(--text-secondary)] border-transparent hover:bg-[var(--bg-elevated)]'
                }`}
              >
                <Database size={13} /> Project Architecture
              </button>
            </div>

            {/* Drawer Body */}
            <div className="flex-1 overflow-y-auto p-4 sm:p-6 space-y-5">
              {drawerTab === 'live' ? (
                apiOnline ? (
                  <TelemetryView apiBase={apiBase} showToast={showToast} isAdmin={isAdmin} />
                ) : (
                  <div className="rounded-2xl p-8 text-center text-xs text-[var(--text-muted)] bg-[var(--bg-elevated)]/40 border border-[var(--border-subtle)]">
                    Telemetry stream will reconnect automatically as soon as the Go API is back online.
                  </div>
                )
              ) : (
                <ArchitectureOverview isAdmin={isAdmin} />
              )}
            </div>
          </aside>
        </div>
      )}
    </>
  );
}
