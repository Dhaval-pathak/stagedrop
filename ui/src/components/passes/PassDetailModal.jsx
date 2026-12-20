import React, { useEffect } from 'react';
import {
  ArrowLeft,
  Calendar,
  Copy,
  MapPin,
  Printer,
  Share2,
  ShieldCheck,
  Sparkles,
  Ticket,
  User
} from 'lucide-react';
import { formatINR } from '../../lib/api';

/**
 * Deterministic visual entry QR stub shared between compact pass cards and the full ticket detail modal.
 */
export function QrStub({ seed = 'stagedrop', size = 58 }) {
  const cells = [];
  let hash = 0;
  for (let i = 0; i < seed.length; i++) {
    hash = (hash * 31 + seed.charCodeAt(i)) >>> 0;
  }
  for (let r = 0; r < 7; r++) {
    for (let c = 0; c < 7; c++) {
      const corner = (r < 2 && c < 2) || (r < 2 && c > 4) || (r > 4 && c < 2);
      const on = corner || (((hash >> ((r * 7 + c) % 24)) ^ (r + c)) & 1) === 1;
      if (on) {
        cells.push(
          <rect
            key={`${r}_${c}`}
            x={c * 8 + 2}
            y={r * 8 + 2}
            width="6.5"
            height="6.5"
            rx="1.2"
            fill="#0f172a"
          />
        );
      }
    }
  }
  return (
    <svg
      width={size}
      height={size}
      viewBox="0 0 60 60"
      aria-label="Digital Entry QR Code"
      className="bg-white p-1.5 rounded-xl shrink-0"
    >
      {cells}
    </svg>
  );
}

export default function PassDetailModal({ order, matchedEvent, buyerName, onClose, showToast }) {
  useEffect(() => {
    if (!order) return;
    const onKey = (e) => {
      if (e.key === 'Escape') onClose();
    };
    document.addEventListener('keydown', onKey);
    return () => document.removeEventListener('keydown', onKey);
  }, [order, onClose]);

  if (!order) return null;

  const showStartsAt = matchedEvent?.startsAt || order.created_at;
  const attendee = order.user_name || buyerName || 'Ticket Holder';
  const seatText = order.seat_labels || `${order.quantity} General Admission`;
  const bookingCode = String(order.id || 'STGDROP').replace(/^ord_/, '').slice(0, 8).toUpperCase();

  const copyText = (val, label) => {
    navigator.clipboard?.writeText(val);
    showToast(`${label} copied (${val})`, 'info');
  };

  return (
    <div
      role="dialog"
      aria-modal="true"
      aria-labelledby="pass-detail-title"
      className="animate-backdrop-in fixed inset-0 z-50 flex items-center justify-center bg-black/82 backdrop-blur-md p-2.5 sm:p-4"
      onClick={onClose}
    >
      <div
        className="animate-modal-pop w-full max-w-md max-h-[94vh] flex flex-col rounded-3xl overflow-hidden bg-[var(--bg-surface)] text-[var(--text-primary)] border border-[var(--border-strong)] shadow-2xl"
        onClick={(e) => e.stopPropagation()}
      >
        {/* Top Confirmation Bar (Coral-to-Amber Accent Glow) */}
        <div className="px-4 py-3.5 bg-gradient-to-r from-rose-500/15 via-orange-500/10 to-amber-500/15 border-b border-[var(--border-subtle)] flex items-center justify-between gap-3 shrink-0">
          <button
            type="button"
            onClick={onClose}
            aria-label="Back to passes"
            className="w-8 h-8 rounded-full flex items-center justify-center bg-[var(--bg-elevated)] border border-[var(--border-subtle)] text-[var(--text-primary)] hover:border-[var(--accent)] active:scale-95 transition cursor-pointer"
          >
            <ArrowLeft size={16} />
          </button>

          <div className="flex items-center gap-1.5 text-sm font-extrabold tracking-tight">
            <ShieldCheck size={16} className="text-[var(--success)]" />
            <span>Booking Confirmed</span>
          </div>

          <button
            type="button"
            onClick={() => copyText(order.id, 'Pass ID')}
            aria-label="Share or Copy Pass ID"
            className="w-8 h-8 rounded-full flex items-center justify-center bg-[var(--bg-elevated)] border border-[var(--border-subtle)] text-[var(--text-secondary)] hover:text-[var(--text-primary)] active:scale-95 transition cursor-pointer"
          >
            <Share2 size={14} />
          </button>
        </div>

        {/* Scrollable Centered Boarding Pass Card */}
        <div className="flex-1 overflow-y-auto px-4 sm:px-6 py-5 space-y-4">
          <div className="rounded-2xl bg-[var(--bg-elevated)]/65 border border-[var(--border-subtle)] p-4 sm:p-5 space-y-4 text-center">
            {/* Centered Title & Event Spec Line */}
            <div className="space-y-1">
              <h2 id="pass-detail-title" className="text-lg sm:text-xl font-extrabold leading-snug tracking-tight">
                {order.event_title}
              </h2>
              <p className="text-xs text-[var(--text-secondary)] font-medium">
                {matchedEvent?.category || 'Live Event'} · {order.ticket_type}
                {order.showtime_label ? ` · ${order.showtime_label}` : ''}
              </p>
            </div>

            {/* Hero Centered QR Framed with StageDrop Coral -> Sunset -> Amber Ring */}
            <div className="flex justify-center py-1">
              <div className="p-[3px] rounded-2xl bg-gradient-to-br from-rose-500 via-orange-500 to-amber-400 shadow-[0_10px_30px_rgba(244,63,94,0.28)]">
                <QrStub seed={order.id} size={146} />
              </div>
            </div>

            <div className="border-t border-dashed border-[var(--border-strong)]" />

            {/* Clean Sectioned Detail Rows (Left-Aligned Hierarchy) */}
            <div className="space-y-3 text-left text-xs">
              <div>
                <div className="text-[11px] font-semibold text-[var(--text-muted)] flex items-center gap-1.5">
                  <Calendar size={12} className="text-[var(--accent-bright)]" /> Date and time
                </div>
                <div className="font-bold text-sm mt-0.5 text-[var(--text-primary)]">
                  {new Date(showStartsAt).toLocaleDateString('en-IN', {
                    day: 'numeric',
                    month: 'short',
                    weekday: 'short'
                  })}
                  {order.showtime_label ? ` · ${order.showtime_label}` : ''}
                </div>
              </div>

              <div>
                <div className="text-[11px] font-semibold text-[var(--text-muted)] flex items-center gap-1.5">
                  <Ticket size={12} className="text-[var(--warning)]" /> Seat details
                </div>
                <div className="font-extrabold text-sm mt-0.5 text-[var(--accent-bright)] font-mono break-words">
                  {order.quantity} ticket{order.quantity > 1 ? 's' : ''}, {order.ticket_type}: {seatText}
                </div>
              </div>

              <div className="flex items-start justify-between gap-3">
                <div className="min-w-0">
                  <div className="text-[11px] font-semibold text-[var(--text-muted)] flex items-center gap-1.5">
                    <MapPin size={12} className="text-[var(--info)]" /> Venue &amp; Attendee
                  </div>
                  <div className="font-bold text-sm mt-0.5 truncate">
                    {order.venue || 'Main Venue'}
                    {order.city ? `, ${order.city}` : ''}
                  </div>
                  <div className="text-[11px] text-[var(--text-secondary)] flex items-center gap-1 mt-0.5">
                    <User size={11} /> {attendee} · Paid {formatINR(order.amount)}
                  </div>
                </div>
              </div>
            </div>

            {/* StageDrop Coral/Amber Priority Pass Strip (Replaces third-party DineCoins) */}
            <div className="rounded-xl px-3 py-2.5 bg-gradient-to-r from-amber-500/15 via-rose-500/10 to-sky-500/15 border border-amber-500/25 flex items-center justify-center gap-2 text-[11px] font-bold">
              <Sparkles size={13} className="text-[var(--warning)] shrink-0" />
              <span>StageDrop Flash Pass · Verified Instant Entry</span>
            </div>

            {/* Booking Codes Footer */}
            <div className="pt-1 space-y-1 text-[11px] font-mono text-[var(--text-muted)]">
              <div className="flex items-center justify-center gap-2">
                <span>Booking code: <b className="text-[var(--text-primary)]">{bookingCode}</b></span>
                <button
                  type="button"
                  onClick={() => copyText(bookingCode, 'Booking code')}
                  className="inline-flex items-center gap-1 px-1.5 py-0.5 rounded bg-[var(--bg-surface)] border border-[var(--border-subtle)] text-[10px] hover:border-[var(--accent)] active:scale-95 transition cursor-pointer"
                >
                  <Copy size={10} /> Copy
                </button>
              </div>
              <div className="truncate">Booking ID: {order.id}</div>
            </div>
          </div>
        </div>

        {/* Action Footer */}
        <div className="px-4 sm:px-6 py-3 border-t border-[var(--border-subtle)] bg-[var(--bg-elevated)]/90 flex items-center justify-between gap-2.5 shrink-0">
          <button
            type="button"
            onClick={() => window.print()}
            className="inline-flex items-center gap-1.5 px-3.5 py-2 rounded-xl text-xs font-semibold bg-[var(--bg-surface)] border border-[var(--border-subtle)] hover:bg-[var(--bg-hover)] active:scale-95 transition cursor-pointer"
          >
            <Printer size={14} className="text-[var(--accent-bright)]" /> Print / Save
          </button>
          <button
            type="button"
            onClick={onClose}
            className="inline-flex items-center gap-1.5 px-5 py-2 rounded-xl text-xs font-bold bg-gradient-to-r from-rose-500 to-orange-500 text-white hover:opacity-95 active:scale-95 transition cursor-pointer shadow-sm"
          >
            Done
          </button>
        </div>
      </div>
    </div>
  );
}
