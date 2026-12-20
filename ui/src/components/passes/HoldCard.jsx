import React, { useEffect, useState } from 'react';
import { Clock, CreditCard } from 'lucide-react';
import { formatINR } from '../../lib/api';

export default function HoldCard({ res, onCheckout, loading }) {
  const [timeLeft, setTimeLeft] = useState(0);

  useEffect(() => {
    const exp = new Date(res.expiresAt).getTime();
    const tick = () => setTimeLeft(Math.max(0, Math.floor((exp - Date.now()) / 1000)));
    tick();
    const id = setInterval(tick, 1000);
    return () => clearInterval(id);
  }, [res.expiresAt]);

  const mins = String(Math.floor(timeLeft / 60)).padStart(2, '0');
  const secs = String(timeLeft % 60).padStart(2, '0');
  const expired = timeLeft <= 0;
  const pctLeft = Math.min(100, Math.round((timeLeft / 300) * 100));

  return (
    <div
      className={`rounded-2xl p-4 bg-[var(--bg-surface)] border border-[var(--border-subtle)] border-l-4 ${
        expired ? 'border-l-rose-500' : 'border-l-amber-500'
      } flex flex-col gap-3 shadow-sm`}
    >
      <div className="flex items-center justify-between gap-2">
        <strong className="text-sm font-bold truncate">{res.eventTitle}</strong>
        <span
          className={`inline-flex items-center gap-1 px-2.5 py-0.5 rounded-full font-mono text-[11px] font-bold ${
            expired ? 'bg-[var(--danger-soft)] text-[var(--danger)]' : 'bg-[var(--warning-soft)] text-[var(--warning)]'
          }`}
        >
          <Clock size={11} /> {expired ? 'EXPIRED' : `${mins}:${secs}`}
        </span>
      </div>
      <div className="h-1 rounded-full bg-[var(--bg-elevated)] overflow-hidden">
        <div
          style={{ width: `${pctLeft}%` }}
          className={`h-full transition-all duration-1000 ${expired ? 'bg-rose-500' : 'bg-amber-500'}`}
        />
      </div>
      <div className="text-xs text-[var(--text-secondary)]">
        {res.showtimeLabel ? <>{res.showtimeLabel} · </> : null}
        Tier: <b className="text-[var(--text-primary)]">{res.ticketType}</b> · Seats:{' '}
        <b className="font-mono text-[var(--text-primary)]">{res.seatLabels || `${res.quantity}x`}</b> · Total:{' '}
        <b className="text-[var(--text-primary)]">{formatINR(res.totalPrice)}</b>
      </div>
      <button
        disabled={expired || loading}
        onClick={() => onCheckout(res.reservationId)}
        className="inline-flex items-center justify-center gap-1.5 px-4 py-2 rounded-xl text-xs font-semibold bg-gradient-to-r from-rose-500 to-orange-500 text-white hover:opacity-95 active:scale-95 disabled:opacity-45 transition cursor-pointer"
      >
        <CreditCard size={14} /> Pay &amp; Confirm ({formatINR(res.totalPrice)})
      </button>
    </div>
  );
}
