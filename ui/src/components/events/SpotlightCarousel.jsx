import React, { useEffect, useMemo, useRef, useState } from 'react';
import { ChevronLeft, ChevronRight, Sparkles } from 'lucide-react';
import { formatINR } from '../../lib/api';

export default function SpotlightCarousel({ events, onBook }) {
  const [activeIdx, setActiveIdx] = useState(0);
  const [paused, setPaused] = useState(false);
  const [dragX, setDragX] = useState(0);
  const [desktopPerPage, setDesktopPerPage] = useState(3);
  const touchStartX = useRef(null);

  const slides = useMemo(() => {
    if (!events || events.length === 0) return [];
    const priorityBadges = new Set(['Flash Drop', 'Flagship', 'Headline', 'Beach Stage', 'Matchday', 'Selling Fast']);
    const featured = events.filter((e) => priorityBadges.has(e.badgeLabel));
    const rest = events.filter((e) => !priorityBadges.has(e.badgeLabel));
    return [...featured, ...rest].slice(0, 6);
  }, [events]);

  useEffect(() => {
    const syncCols = () => setDesktopPerPage(window.innerWidth >= 1024 ? 3 : 2);
    syncCols();
    window.addEventListener('resize', syncCols);
    return () => window.removeEventListener('resize', syncCols);
  }, []);

  useEffect(() => {
    if (paused || slides.length <= 1) return;
    const timer = setInterval(() => {
      setActiveIdx((prev) => (prev + 1) % slides.length);
    }, 4500);
    return () => clearInterval(timer);
  }, [paused, slides.length]);

  if (slides.length === 0) return null;

  const n = slides.length;
  const step = (delta) => setActiveIdx((prev) => (prev + delta + n) % n);

  const onTouchStart = (e) => {
    touchStartX.current = e.touches[0].clientX;
    setPaused(true);
    setDragX(0);
  };

  const onTouchMove = (e) => {
    if (touchStartX.current === null) return;
    setDragX(e.touches[0].clientX - touchStartX.current);
  };

  const onTouchEnd = () => {
    if (Math.abs(dragX) > 42) {
      step(dragX < 0 ? 1 : -1);
    }
    touchStartX.current = null;
    setDragX(0);
    setTimeout(() => setPaused(false), 3000);
  };

  const maxDesktopOffset = Math.max(0, n - desktopPerPage);
  const desktopStart = Math.min(activeIdx, maxDesktopOffset);

  const renderCardInner = (ev, isActiveCard = true) => {
    const soldOut = ev.totalRemaining <= 0;
    const dateStr = new Date(ev.startsAt).toLocaleDateString('en-IN', {
      day: 'numeric',
      month: 'short'
    });
    return (
      <>
        {ev.imageUrl && (
          <img
            src={ev.imageUrl}
            alt={ev.title}
            draggable={false}
            className="absolute inset-0 w-full h-full object-cover group-hover:scale-105 transition-transform duration-700"
          />
        )}
        <div
          className="absolute inset-0 pointer-events-none"
          style={{
            background:
              'radial-gradient(circle at 18% 92%, rgba(244, 63, 94, 0.28), transparent 55%), radial-gradient(circle at 86% 88%, rgba(245, 158, 11, 0.20), transparent 52%), linear-gradient(to top, rgba(9, 11, 16, 0.96) 0%, rgba(15, 23, 42, 0.56) 46%, rgba(0, 0, 0, 0.14) 100%)'
          }}
        />

        {/* Single Clean Top-Right Refractive Glass Pill */}
        <div className="relative z-10 p-3.5 flex justify-end">
          <span
            style={{ boxShadow: 'inset 0 1px 0 rgba(255, 255, 255, 0.22)' }}
            className="px-3 py-1 rounded-full text-[11px] font-semibold bg-black/45 backdrop-blur-md border border-white/25 text-white/95"
          >
            {ev.badgeLabel}
          </span>
        </div>

        {/* Centered Editorial Overlay */}
        <div className="absolute inset-x-0 bottom-0 z-10 p-4 sm:p-5 text-white flex flex-col items-center text-center gap-2.5">
          <h3 className="text-xl sm:text-[22px] font-extrabold leading-tight tracking-tight drop-shadow line-clamp-2">
            {ev.title}
          </h3>

          <div className="flex flex-wrap items-center justify-center gap-1.5 text-[11px] font-medium">
            <span
              style={{ boxShadow: 'inset 0 1px 0 rgba(255, 255, 255, 0.22)' }}
              className="px-3 py-0.5 rounded-full bg-white/10 border border-white/25 backdrop-blur-md text-white/95"
            >
              {ev.seatLayout === 'STADIUM_CENTER' ? `${ev.category} · 360°` : ev.category}
            </span>
            <span
              style={{ boxShadow: 'inset 0 1px 0 rgba(255, 255, 255, 0.22)' }}
              className="px-3 py-0.5 rounded-full bg-white/10 border border-white/25 backdrop-blur-md text-white/95"
            >
              {ev.city} · {dateStr}
            </span>
          </div>

          {isActiveCard && (
            <div className="pt-0.5 flex items-center justify-center gap-2">
              <button
                type="button"
                disabled={soldOut}
                onClick={(e) => {
                  e.stopPropagation();
                  onBook(ev.eventId);
                }}
                className="px-5 py-2 rounded-full bg-gradient-to-r from-rose-500 via-rose-500 to-orange-500 text-white text-xs font-extrabold shadow-[0_8px_24px_rgba(244,63,94,0.45)] hover:opacity-95 active:scale-95 disabled:opacity-50 transition-all cursor-pointer"
              >
                {soldOut ? 'Sold Out' : 'Book tickets'}
              </button>

              <span
                style={{ boxShadow: 'inset 0 1px 0 rgba(255, 255, 255, 0.22)' }}
                className="px-3 py-2 rounded-full bg-black/45 border border-amber-400/35 backdrop-blur-md text-amber-200 text-xs font-bold"
              >
                {formatINR(ev.lowestPrice)}
              </span>
            </div>
          )}
        </div>
      </>
    );
  };

  return (
    <section
      className="space-y-3"
      onMouseEnter={() => setPaused(true)}
      onMouseLeave={() => setPaused(false)}
    >
      <div className="flex items-center justify-between px-1">
        <div className="flex items-center gap-2">
          <Sparkles size={16} className="text-[var(--warning)]" />
          <h2 className="text-base sm:text-lg font-extrabold tracking-tight">In the Spotlight</h2>
        </div>

        {/* Desktop Arrow Navigation */}
        <div className="hidden sm:flex items-center gap-2">
          <button
            type="button"
            onClick={() => step(-1)}
            aria-label="Previous spotlight show"
            className="w-8 h-8 rounded-full flex items-center justify-center bg-[var(--bg-surface)] border border-[var(--border-subtle)] text-[var(--text-primary)] hover:border-[var(--accent)] active:scale-95 transition cursor-pointer shadow-sm"
          >
            <ChevronLeft size={16} />
          </button>
          <button
            type="button"
            onClick={() => step(1)}
            aria-label="Next spotlight show"
            className="w-8 h-8 rounded-full flex items-center justify-center bg-[var(--bg-surface)] border border-[var(--border-subtle)] text-[var(--text-primary)] hover:border-[var(--accent)] active:scale-95 transition cursor-pointer shadow-sm"
          >
            <ChevronRight size={16} />
          </button>
        </div>
      </div>

      {/* Mobile Center-Focused Scale + Touch Swipe Carousel (matches District Spotlight slider) */}
      <div
        className="sm:hidden relative h-[380px] w-full overflow-hidden touch-pan-y select-none -mx-3 px-3 box-content"
        onTouchStart={onTouchStart}
        onTouchMove={onTouchMove}
        onTouchEnd={onTouchEnd}
      >
        {slides.map((ev, idx) => {
          let offset = idx - activeIdx;
          if (offset > n / 2) offset -= n;
          if (offset < -n / 2) offset += n;

          const visible = Math.abs(offset) <= 1;
          const isCenter = offset === 0;
          const scale = isCenter ? 1 : 0.87;
          const opacity = isCenter ? 1 : Math.abs(offset) === 1 ? 0.78 : 0;
          const zIndex = isCenter ? 20 : Math.abs(offset) === 1 ? 10 : 0;

          const soldOut = ev.totalRemaining <= 0;

          return (
            <article
              key={ev.eventId}
              onClick={() => {
                if (isCenter) {
                  if (!soldOut) onBook(ev.eventId);
                } else {
                  setActiveIdx(idx);
                }
              }}
              style={{
                background: ev.imageUrl ? '#09090b' : ev.posterGradient,
                transform: `translate3d(calc(-50% + ${offset * 98}% + ${dragX}px), -50%, 0) scale(${scale})`,
                opacity,
                zIndex,
                transition: dragX !== 0 ? 'none' : 'transform 460ms cubic-bezier(0.22, 1, 0.36, 1), opacity 420ms ease'
              }}
              className={`group absolute left-1/2 top-1/2 w-[72vw] max-w-[282px] aspect-[3/4] rounded-[24px] overflow-hidden border shadow-2xl cursor-pointer ${
                isCenter ? 'border-white/20' : 'border-white/10'
              } ${!visible ? 'pointer-events-none' : ''}`}
            >
              {renderCardInner(ev, isCenter)}
            </article>
          );
        })}
      </div>

      {/* Desktop Smooth Multi-Card Slider */}
      <div className="hidden sm:block overflow-hidden rounded-2xl">
        <div
          className="flex gap-4 transition-transform duration-500 ease-[cubic-bezier(0.22,1,0.36,1)]"
          style={{
            transform: `translateX(calc(-${desktopStart} * (100% / ${desktopPerPage} + ${16 / desktopPerPage}px)))`
          }}
        >
          {slides.map((ev) => {
            const soldOut = ev.totalRemaining <= 0;
            return (
              <article
                key={ev.eventId}
                onClick={() => !soldOut && onBook(ev.eventId)}
                style={{ background: ev.imageUrl ? '#09090b' : ev.posterGradient }}
                className="group relative w-[calc(50%-8px)] lg:w-[calc(33.333%-10.67px)] shrink-0 aspect-[4/5] rounded-[22px] overflow-hidden border border-[var(--border-subtle)] hover:border-white/30 transition-all cursor-pointer shadow-lg"
              >
                {renderCardInner(ev, true)}
              </article>
            );
          })}
        </div>
      </div>

      {/* Crisp Dots Indicator */}
      <div className="flex items-center justify-center gap-1.5 pt-0.5">
        {slides.map((ev, idx) => (
          <button
            key={ev.eventId}
            type="button"
            onClick={() => setActiveIdx(idx)}
            aria-label={`Show slide ${idx + 1}`}
            className={`h-1.5 rounded-full transition-all duration-300 cursor-pointer ${
              idx === activeIdx
                ? 'w-6 bg-gradient-to-r from-rose-500 to-orange-500 shadow-[0_0_10px_rgba(244,63,94,0.45)]'
                : 'w-1.5 bg-[var(--border-strong)] hover:bg-[var(--text-muted)]'
            }`}
          />
        ))}
      </div>
    </section>
  );
}
