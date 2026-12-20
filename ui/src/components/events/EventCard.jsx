import React from 'react';
import { MapPin, Ticket, TrendingUp } from 'lucide-react';
import { formatINR } from '../../lib/api';

export default function EventCard({ event, onBook }) {
  const maxSurge = Math.max(...event.tiers.map((t) => t.surge_pct || 0), 0);
  const soldOut = event.totalRemaining <= 0;
  const dateStr = new Date(event.startsAt).toLocaleDateString('en-IN', {
    day: 'numeric',
    month: 'short'
  });

  return (
    <article
      onClick={() => !soldOut && onBook(event.eventId)}
      className={`group rounded-2xl overflow-hidden bg-[var(--bg-surface)] border border-[var(--border-subtle)] hover:border-[var(--border-strong)] hover:-translate-y-0.5 active:scale-[0.98] transition-all flex flex-col shadow-sm ${
        soldOut ? 'opacity-80 cursor-not-allowed' : 'cursor-pointer'
      }`}
    >
      <div
        style={{ background: event.posterGradient }}
        className="relative aspect-[4/5] sm:aspect-[3/4] overflow-hidden text-white flex flex-col justify-between p-2.5 sm:p-3.5"
      >
        {event.imageUrl && (
          <img
            src={event.imageUrl}
            alt={event.title}
            loading="lazy"
            className="absolute inset-0 w-full h-full object-cover group-hover:scale-105 transition-transform duration-500"
          />
        )}
        <div
          className="absolute inset-0 pointer-events-none"
          style={{
            background:
              'radial-gradient(circle at 16% 94%, rgba(244, 63, 94, 0.20), transparent 55%), radial-gradient(circle at 88% 92%, rgba(245, 158, 11, 0.14), transparent 50%), linear-gradient(to top, rgba(9, 11, 16, 0.94) 0%, rgba(15, 23, 42, 0.36) 52%, rgba(0, 0, 0, 0.16) 100%)'
          }}
        />

        <div className="relative z-10 flex items-center justify-between gap-1">
          <span
            style={{ boxShadow: 'inset 0 1px 0 rgba(255, 255, 255, 0.2)' }}
            className="px-2 py-0.5 rounded-full text-[9px] sm:text-[10px] font-bold bg-black/50 border border-white/20 backdrop-blur-md truncate"
          >
            {event.category}
          </span>
          <span
            style={{ boxShadow: 'inset 0 1px 0 rgba(255, 255, 255, 0.2)' }}
            className="px-2 py-0.5 rounded-full text-[9px] sm:text-[10px] font-bold bg-white/15 border border-white/20 backdrop-blur-md truncate"
          >
            {event.seatLayout === 'STADIUM_CENTER' ? '360°' : event.badgeLabel}
          </span>
        </div>

        <div className="relative z-10 space-y-1">
          <h3 className="text-xs sm:text-base font-extrabold leading-snug drop-shadow line-clamp-2">
            {event.title}
          </h3>
          <div className="flex items-center gap-1 text-[10px] sm:text-xs text-white/85 truncate">
            <MapPin size={10} className="text-rose-300 shrink-0" />
            <span className="truncate">{event.city} · {dateStr}</span>
          </div>
        </div>
      </div>

      <div className="p-2.5 sm:p-3.5 flex items-center justify-between gap-2 bg-[var(--bg-surface)]">
        <div className="min-w-0">
          <div className="flex items-center gap-1 text-[10px] text-[var(--text-muted)]">
            <span>{formatINR(event.lowestPrice)}</span>
            {maxSurge > 0 && (
              <span className="inline-flex items-center gap-0.5 text-[var(--warning)] font-bold">
                <TrendingUp size={10} /> Surge
              </span>
            )}
          </div>
          <div className={`text-[10px] sm:text-[11px] font-semibold truncate ${event.totalRemaining <= 15 ? 'text-[var(--warning)]' : 'text-[var(--text-secondary)]'}`}>
            {soldOut ? 'Sold Out' : `${event.totalRemaining} seats left`}
          </div>
        </div>

        <button
          type="button"
          disabled={soldOut}
          onClick={(e) => {
            e.stopPropagation();
            onBook(event.eventId);
          }}
          className="inline-flex items-center gap-1 px-2.5 sm:px-3 py-1.5 rounded-xl text-[10px] sm:text-xs font-bold bg-gradient-to-r from-rose-500 to-orange-500 text-white hover:opacity-95 active:scale-95 disabled:opacity-45 transition-all shrink-0 cursor-pointer shadow-sm"
        >
          <Ticket size={12} /> {soldOut ? 'Full' : 'Book'}
        </button>
      </div>
    </article>
  );
}
