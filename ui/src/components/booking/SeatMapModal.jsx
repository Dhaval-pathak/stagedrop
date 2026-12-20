import React, { useState, useEffect, useMemo } from 'react';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import {
  ArrowLeft,
  X,
  Zap,
  CreditCard,
  TrendingUp,
  MapPin,
  Info,
  Accessibility
} from 'lucide-react';
import StadiumBowlMap from './StadiumBowlMap';
import { formatINR } from '../../lib/api';

export { formatINR };

export default function SeatMapModal({ apiBase, eventId, selectedUser, onClose, onBooked, showToast }) {
  const queryClient = useQueryClient();
  const [selectedShowtimeId, setSelectedShowtimeId] = useState('');
  const [selectedIds, setSelectedIds] = useState([]);

  useEffect(() => {
    setSelectedShowtimeId('');
    setSelectedIds([]);
  }, [eventId]);

  const seatsQuery = useQuery({
    queryKey: ['seats', eventId, selectedShowtimeId],
    queryFn: async () => {
      const qs = selectedShowtimeId ? `?showtimeId=${encodeURIComponent(selectedShowtimeId)}` : '';
      const res = await fetch(`${apiBase}/api/events/${eventId}/seats${qs}`);
      if (!res.ok) throw new Error('Unable to load seats right now');
      return res.json();
    },
    refetchInterval: 3500
  });

  const data = seatsQuery.data;
  const activeShowtimeId = selectedShowtimeId || data?.activeShowtimeId || '';

  const bookMutation = useMutation({
    mutationFn: async ({ autoPay, chosenSeats, activeTier }) => {
      const idemKey = `seat_${selectedUser}_${eventId}_${activeShowtimeId}_${Date.now()}`;
      const rRes = await fetch(`${apiBase}/api/reserve`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          userId: selectedUser,
          eventId,
          showtimeId: activeShowtimeId,
          ticketType: activeTier,
          seatIds: chosenSeats,
          idempotencyKey: idemKey
        })
      });
      const rData = await rRes.json();
      if (!rRes.ok) throw new Error(rData.error || 'Those seats are no longer available');

      if (!autoPay) return { mode: 'hold', resData: rData };

      const cRes = await fetch(`${apiBase}/api/checkout/${rData.reservationId}`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          userId: selectedUser,
          paymentReference: `pay_${Math.random().toString(36).slice(2, 9)}`,
          idempotencyKey: `chk_${rData.reservationId}`
        })
      });
      const cData = await cRes.json();
      if (!cRes.ok) throw new Error(cData.error || 'Could not complete checkout right now');
      return { mode: 'paid', orderData: cData };
    },
    onSuccess: (result, vars) => {
      if (result.mode === 'paid') {
        showToast(`Pass confirmed! Seats ${vars.chosenLabels.join(', ')} are yours.`, 'success');
      } else {
        showToast(`Reserved ${vars.chosenLabels.join(', ')} for 5 minutes—complete checkout in My Passes!`, 'info');
      }
      queryClient.invalidateQueries({ queryKey: ['seats', eventId] });
      onBooked('passes');
      onClose();
    },
    onError: (err) => {
      showToast(err.message, 'error');
      setSelectedIds([]);
      queryClient.invalidateQueries({ queryKey: ['seats', eventId] });
    }
  });

  const event = data?.event;
  const showtimes = data?.showtimes || [];
  const tiers = data?.tiers?.length ? data.tiers : event?.tiers || [];

  const seats = useMemo(() => {
    const raw = data?.seats || [];
    const seen = new Map();
    for (const s of raw) {
      if (!seen.has(s.label)) seen.set(s.label, s);
    }
    return [...seen.values()];
  }, [data?.seats]);

  const activeShowtime = showtimes.find((s) => s.id === activeShowtimeId) || showtimes[0];

  const selectedSeats = useMemo(
    () => seats.filter((s) => selectedIds.includes(s.id)),
    [seats, selectedIds]
  );

  const selectedTier = selectedSeats[0]?.ticketType || '';
  const unitPrice = parseFloat(selectedSeats[0]?.price || '0');
  const totalCost = unitPrice * selectedSeats.length;

  const activeTierObj = tiers.find((t) => t.ticket_type === selectedTier);
  const baseUnitPrice = parseFloat(activeTierObj?.base_price || unitPrice || '0');
  const surgePerSeat = Math.max(0, unitPrice - baseUnitPrice);

  const handleSelectShowtime = (stId) => {
    if (stId === activeShowtimeId) return;
    setSelectedIds([]);
    setSelectedShowtimeId(stId);
  };

  const toggleSeat = (seat) => {
    if (seat.status !== 'AVAILABLE') return;
    if (selectedIds.includes(seat.id)) {
      setSelectedIds((prev) => prev.filter((id) => id !== seat.id));
      return;
    }
    if (selectedTier && seat.ticketType !== selectedTier) {
      setSelectedIds([seat.id]);
      showToast(`Switched selection to ${seat.ticketType} section`, 'info');
      return;
    }
    if (selectedIds.length >= 6) {
      showToast('You can select up to 6 seats per order', 'error');
      return;
    }
    setSelectedIds((prev) => [...prev, seat.id]);
  };

  const tiersOrder = ['VIP', 'GOLD', 'GENERAL'];
  const groupedSections = useMemo(() => {
    return tiersOrder
      .map((tierName) => {
        const tierObj = tiers.find((t) => t.ticket_type === tierName);
        const tierSeats = seats.filter((s) => s.ticketType === tierName);
        if (!tierObj || tierSeats.length === 0) return null;

        const rowNames = [...new Set(tierSeats.map((s) => s.rowLabel))].sort((a, b) => b.localeCompare(a));
        const rows = rowNames.map((rowLbl) => {
          const ordered = tierSeats
            .filter((s) => s.rowLabel === rowLbl)
            .sort((a, b) => b.seatNumber - a.seatNumber);

          if (ordered.length >= 14) {
            return {
              rowLbl,
              blocks: [ordered.slice(0, 3), ordered.slice(3, 11), ordered.slice(11)]
            };
          }
          if (ordered.length >= 10) {
            return {
              rowLbl,
              blocks: [ordered.slice(0, 2), ordered.slice(2, 8), ordered.slice(8)]
            };
          }
          return { rowLbl, blocks: [ordered] };
        });

        return { tierName, tierObj, rows };
      })
      .filter(Boolean);
  }, [tiers, seats]);

  const showDate = activeShowtime?.startsAt || event?.startsAt;
  const dateObj = showDate ? new Date(showDate) : null;

  return (
    <div
      role="dialog"
      aria-modal="true"
      aria-labelledby="seatmap-title"
      className="animate-backdrop-in fixed inset-0 z-50 flex items-center justify-center bg-black/80 backdrop-blur-sm p-2 sm:p-4"
      onClick={onClose}
    >
      <div
        className="animate-modal-pop w-full max-w-4xl max-h-[94vh] flex flex-col rounded-2xl overflow-hidden bg-[var(--bg-surface)] text-[var(--text-primary)] border border-[var(--border-subtle)] shadow-2xl"
        onClick={(e) => e.stopPropagation()}
      >
        {/* Top StageDrop Arena Header */}
        <div className="px-3 sm:px-6 pt-3.5 pb-3 border-b border-[var(--border-subtle)] flex items-center justify-between gap-2 sm:gap-3 shrink-0">
          <div className="flex items-center gap-2.5 sm:gap-3 min-w-0">
            <button
              type="button"
              onClick={onClose}
              aria-label="Back to Events"
              className="w-8 h-8 sm:w-9 sm:h-9 rounded-full flex items-center justify-center text-[var(--text-primary)] hover:bg-[var(--bg-elevated)] transition shrink-0 cursor-pointer"
            >
              <ArrowLeft size={18} />
            </button>
            <div className="min-w-0">
              <h2 id="seatmap-title" className="text-sm sm:text-lg font-extrabold tracking-tight truncate">
                {event?.title || 'Loading Show...'}
              </h2>
              <p className="text-[11px] sm:text-xs text-[var(--text-secondary)] flex items-center gap-1.5 truncate">
                <MapPin size={12} className="shrink-0 text-[var(--accent-bright)]" />
                {event ? `${event.venue}, ${event.city}` : 'Fetching venue details'}
              </p>
            </div>
          </div>

          <div className="flex items-center gap-2 shrink-0">
            <button
              type="button"
              onClick={onClose}
              aria-label="Close"
              className="w-8 h-8 rounded-full flex items-center justify-center bg-[var(--bg-elevated)] border border-[var(--border-subtle)] text-[var(--text-secondary)] hover:text-[var(--text-primary)] active:scale-95 transition cursor-pointer"
            >
              <X size={15} />
            </button>
          </div>
        </div>

        {/* Wrapping Showtime Pills + Tier Strip (zero horizontal overflow on 390px mobile) */}
        <div className="px-3 sm:px-6 py-2.5 border-b border-[var(--border-subtle)] bg-[var(--bg-elevated)]/45 flex flex-wrap items-center justify-between gap-2.5 shrink-0">
          {showtimes.length > 0 ? (
            <div className="flex flex-wrap items-center gap-2 w-full sm:w-auto">
              {dateObj && (
                <div className="pr-2.5 border-r border-[var(--border-subtle)] shrink-0 text-left">
                  <div className="text-[10px] font-bold text-[var(--text-muted)] uppercase">
                    {dateObj.toLocaleDateString('en-IN', { weekday: 'short' })}
                  </div>
                  <div className="text-xs sm:text-sm font-extrabold whitespace-nowrap">
                    {dateObj.toLocaleDateString('en-IN', { day: '2-digit', month: 'short' })}
                  </div>
                </div>
              )}

              <div className="flex flex-wrap items-center gap-1.5 sm:gap-2">
                {showtimes.map((st) => {
                  const isActive = st.id === activeShowtimeId;
                  return (
                    <button
                      key={st.id}
                      type="button"
                      onClick={() => handleSelectShowtime(st.id)}
                      className={`px-2.5 sm:px-3.5 py-1.5 rounded-xl border text-center transition shrink-0 cursor-pointer ${
                        isActive
                          ? 'bg-[var(--accent-soft)] border-[var(--accent)] text-[var(--text-primary)] shadow-sm'
                          : 'bg-[var(--bg-surface)]/70 border-[var(--border-subtle)] text-[var(--text-secondary)] hover:border-[var(--border-strong)]'
                      }`}
                    >
                      <div className="text-[11px] sm:text-xs font-extrabold leading-tight whitespace-nowrap">
                        {st.slotLabel}
                      </div>
                      <div className="text-[9px] font-bold tracking-wider text-[var(--text-muted)] uppercase mt-0.5">
                        {st.formatLabel}
                      </div>
                    </button>
                  );
                })}
              </div>
            </div>
          ) : (
            <div className="text-xs font-semibold text-[var(--text-secondary)]">Standard Arena Admission</div>
          )}

          {/* Compact Tier Badges */}
          <div className="hidden sm:flex items-center gap-1.5 flex-wrap">
            {tiers.map((t) => (
              <span
                key={t.ticket_type}
                className={`px-2.5 py-1 rounded-lg text-[11px] font-bold border ${
                  selectedTier === t.ticket_type
                    ? 'bg-[var(--accent-soft)] border-[var(--accent)] text-[var(--accent-bright)]'
                    : 'bg-[var(--bg-surface)] border-[var(--border-subtle)] text-[var(--text-secondary)]'
                }`}
              >
                {t.ticket_type} · {formatINR(t.price)}
              </span>
            ))}
          </div>
        </div>

        {/* Seat Grid (fits 390px mobile cleanly with zero horizontal overflow) */}
        <div className="flex-1 overflow-y-auto overflow-x-hidden px-2.5 sm:px-6 py-4 space-y-5">
          {seatsQuery.isPending || !data ? (
            <div className="py-16 text-center text-sm text-[var(--text-muted)]">
              Loading seat map...
            </div>
          ) : (
            <>
              {event?.seatLayout === 'STADIUM_CENTER' ? (
                <StadiumBowlMap
                  seats={seats}
                  tiers={tiers}
                  selectedIds={selectedIds}
                  onToggleSeat={toggleSeat}
                />
              ) : (
                <div className="w-full flex flex-col items-center space-y-4 sm:space-y-5">
                  {groupedSections.map(({ tierName, tierObj, rows }) => (
                    <div key={tierName} className="w-full space-y-2">
                      {/* Centered Tier Price Header */}
                      <div className="flex items-center justify-center gap-2 sm:gap-3">
                        <span className="h-px flex-1 max-w-[90px] sm:max-w-[140px] bg-[var(--border-subtle)]" />
                        <div className="inline-flex items-center gap-1.5 sm:gap-2 text-[11px] sm:text-xs font-extrabold tracking-wide text-[var(--text-secondary)]">
                          <span>
                            {tierName}: {formatINR(tierObj.price)}
                          </span>
                          {tierObj.surge_pct > 0 && (
                            <span className="inline-flex items-center gap-0.5 px-1.5 py-0.5 rounded-full text-[10px] font-bold bg-[var(--warning-soft)] text-[var(--warning)]">
                              <TrendingUp size={10} /> +{tierObj.surge_pct}%
                            </span>
                          )}
                          <span className="text-[10px] font-mono font-medium text-[var(--text-muted)]">
                            ({tierObj.remaining_capacity} left)
                          </span>
                        </div>
                        <span className="h-px flex-1 max-w-[90px] sm:max-w-[140px] bg-[var(--border-subtle)]" />
                      </div>

                      {/* Rows */}
                      <div className="space-y-1 sm:space-y-1.5 flex flex-col items-center">
                        {rows.map(({ rowLbl, blocks }) => (
                          <div key={rowLbl} className="flex items-center justify-center gap-1.5 sm:gap-3">
                            <span className="w-3.5 sm:w-5 text-right text-[10px] sm:text-[11px] font-bold font-mono text-[var(--text-muted)] shrink-0">
                              {rowLbl}
                            </span>
                            <div className="flex items-center gap-1.5 sm:gap-4">
                              {blocks.map((block, bIdx) => (
                                <div key={bIdx} className="flex items-center gap-0.5 sm:gap-1">
                                  {block.map((seat) => {
                                    const isSel = selectedIds.includes(seat.id);
                                    const isOccupied = seat.status !== 'AVAILABLE';
                                    const isBest = seat.isBestSeat && !isOccupied;

                                    let seatCls =
                                      'border-[var(--border-strong)] bg-transparent text-[var(--text-primary)] hover:border-rose-400 hover:bg-rose-500/10 cursor-pointer';
                                    if (isOccupied) {
                                      seatCls =
                                        'border-[var(--border-subtle)] bg-[var(--bg-elevated)]/65 text-[var(--text-muted)] opacity-55 cursor-not-allowed';
                                    } else if (isSel) {
                                      seatCls =
                                        'border-rose-300 bg-rose-500 text-white font-extrabold shadow-[0_0_12px_rgba(244,63,94,0.45)] scale-105 cursor-pointer';
                                    } else if (isBest) {
                                      seatCls =
                                        'border-amber-400/80 bg-amber-500/10 text-[var(--text-primary)] shadow-[inset_0_0_9px_rgba(245,158,11,0.38)] hover:border-amber-300 cursor-pointer';
                                    }

                                    return (
                                      <button
                                        key={seat.id}
                                        type="button"
                                        disabled={isOccupied}
                                        onClick={() => toggleSeat(seat)}
                                        title={`${seat.label} (${seat.ticketType}) · ${seat.status}${seat.isBestSeat ? ' · Prime View' : ''} · ${formatINR(seat.price)}`}
                                        className={`w-[19px] h-[19px] sm:w-[29px] sm:h-[29px] rounded-[5px] sm:rounded-[7px] border text-[9px] sm:text-[10px] font-semibold flex items-center justify-center transition-all active:scale-90 ${seatCls}`}
                                      >
                                        {isOccupied ? (
                                          <X size={10} strokeWidth={2.5} />
                                        ) : seat.seatKind === 'ACCESSIBLE' ? (
                                          <Accessibility size={11} />
                                        ) : (
                                          seat.seatNumber
                                        )}
                                      </button>
                                    );
                                  })}
                                </div>
                              ))}
                            </div>
                          </div>
                        ))}
                      </div>
                    </div>
                  ))}

                  {/* Original Coral-Crimson → Sunset → Amber 3D Perspective Stage */}
                  <div className="pt-3 pb-1 flex flex-col items-center gap-2 w-full">
                    <svg
                      viewBox="0 0 420 42"
                      className="w-full max-w-[300px] sm:max-w-md h-7 sm:h-8 drop-shadow-[0_-4px_14px_rgba(244,63,94,0.35)]"
                      aria-hidden="true"
                    >
                      <defs>
                        <linearGradient id="stageArcCoral" x1="0" y1="0" x2="1" y2="0">
                          <stop offset="0%" stopColor="#f43f5e" stopOpacity="0.9" />
                          <stop offset="50%" stopColor="#f97316" stopOpacity="0.92" />
                          <stop offset="100%" stopColor="#f59e0b" stopOpacity="0.9" />
                        </linearGradient>
                      </defs>
                      <path
                        d="M 28 8 Q 210 22 392 8 L 408 32 Q 210 42 12 32 Z"
                        fill="url(#stageArcCoral)"
                        stroke="#fb7185"
                        strokeOpacity="0.7"
                        strokeWidth="1.2"
                      />
                    </svg>
                    <span className="text-[10px] sm:text-[11px] font-extrabold tracking-[0.22em] text-[var(--warning)] uppercase">
                      STAGE THIS WAY
                    </span>
                  </div>
                </div>
              )}

              {/* 4-Item Coral-Amber Legend */}
              <div className="pt-3 border-t border-[var(--border-subtle)] flex items-center justify-center flex-wrap gap-3.5 sm:gap-7 text-[11px] sm:text-xs font-medium text-[var(--text-secondary)]">
                <span className="inline-flex items-center gap-1.5 sm:gap-2" title="Center viewing seats with optimal stage sightlines">
                  <span className="w-4 h-4 sm:w-5 sm:h-5 rounded-[5px] sm:rounded-[6px] border border-amber-400/80 bg-amber-500/10 shadow-[inset_0_0_8px_rgba(245,158,11,0.38)]" />
                  Prime View
                  <Info size={12} className="text-[var(--text-muted)]" />
                </span>
                <span className="inline-flex items-center gap-1.5 sm:gap-2">
                  <span className="w-4 h-4 sm:w-5 sm:h-5 rounded-[5px] sm:rounded-[6px] border border-[var(--border-strong)] bg-transparent" />
                  Available
                </span>
                <span className="inline-flex items-center gap-1.5 sm:gap-2">
                  <span className="w-4 h-4 sm:w-5 sm:h-5 rounded-[5px] sm:rounded-[6px] border border-[var(--border-subtle)] bg-[var(--bg-elevated)]/65 flex items-center justify-center text-[var(--text-muted)]">
                    <X size={10} />
                  </span>
                  Occupied
                </span>
                <span className="inline-flex items-center gap-1.5 sm:gap-2">
                  <span className="w-4 h-4 sm:w-5 sm:h-5 rounded-[5px] sm:rounded-[6px] border border-rose-300 bg-rose-500 shadow-[0_0_10px_rgba(244,63,94,0.45)]" />
                  Selected
                </span>
              </div>
            </>
          )}
        </div>

        {/* Sticky Checkout Summary Bar */}
        <div className="px-3 sm:px-6 py-3 border-t border-[var(--border-subtle)] bg-[var(--bg-elevated)]/90 flex flex-wrap items-center justify-between gap-2.5 shrink-0">
          {selectedSeats.length > 0 ? (
            <>
              <div className="space-y-0.5">
                <div className="text-xs font-bold flex items-center gap-1.5 flex-wrap">
                  <span>
                    {selectedSeats.length} Seat{selectedSeats.length > 1 ? 's' : ''} ({selectedTier})
                  </span>
                  <span className="font-mono text-[var(--accent-bright)]">
                    {selectedSeats.map((s) => s.label).join(', ')}
                  </span>
                  {activeShowtime && (
                    <span className="text-[11px] font-medium text-[var(--text-muted)]">
                      · {activeShowtime.slotLabel}
                    </span>
                  )}
                </div>
                <div className="text-[11px] sm:text-xs text-[var(--text-secondary)]">
                  Base {formatINR(baseUnitPrice)}
                  {surgePerSeat > 0 ? ` + Demand ${formatINR(surgePerSeat)}` : ''} × {selectedSeats.length} ={' '}
                  <strong className="text-sm text-[var(--text-primary)]">{formatINR(totalCost)}</strong>
                </div>
              </div>

              <div className="flex items-center gap-2 w-full sm:w-auto justify-end">
                <button
                  type="button"
                  disabled={bookMutation.isPending}
                  onClick={() =>
                    bookMutation.mutate({
                      autoPay: false,
                      chosenSeats: selectedSeats.map((s) => s.id),
                      chosenLabels: selectedSeats.map((s) => s.label),
                      activeTier: selectedTier
                    })
                  }
                  className="inline-flex items-center gap-1.5 px-3 py-2 rounded-xl text-xs font-semibold bg-[var(--bg-surface)] border border-[var(--border-subtle)] hover:bg-[var(--bg-hover)] transition cursor-pointer disabled:opacity-50"
                >
                  <Zap size={14} className="text-[var(--warning)]" /> Hold 5m
                </button>
                <button
                  type="button"
                  disabled={bookMutation.isPending}
                  onClick={() =>
                    bookMutation.mutate({
                      autoPay: true,
                      chosenSeats: selectedSeats.map((s) => s.id),
                      chosenLabels: selectedSeats.map((s) => s.label),
                      activeTier: selectedTier
                    })
                  }
                  className="inline-flex items-center gap-1.5 px-4 py-2 rounded-xl text-xs font-semibold bg-gradient-to-r from-rose-500 to-orange-500 text-white hover:opacity-95 transition cursor-pointer disabled:opacity-50 shadow-lg shadow-rose-500/25"
                >
                  <CreditCard size={14} /> {bookMutation.isPending ? 'Confirming...' : `Pay & Go (${formatINR(totalCost)})`}
                </button>
              </div>
            </>
          ) : (
            <div className="w-full text-center text-xs text-[var(--text-muted)]">
              Tap up to 6 open seats to lock them at live pricing and check out.
            </div>
          )}
        </div>
      </div>
    </div>
  );
}
