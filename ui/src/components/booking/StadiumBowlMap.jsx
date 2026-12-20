import React, { useMemo, useState } from 'react';
import { Accessibility, Armchair, Footprints, RotateCcw, ZoomIn, ZoomOut } from 'lucide-react';
import { formatINR } from '../../lib/api';

function polarToCartesian(cx, cy, r, angleDeg) {
  const rad = (angleDeg * Math.PI) / 180;
  return {
    x: cx + r * Math.cos(rad),
    y: cy + r * Math.sin(rad)
  };
}

function buildWedgePath(cx, cy, innerR, outerR, startDeg, endDeg) {
  const p1 = polarToCartesian(cx, cy, outerR, startDeg);
  const p2 = polarToCartesian(cx, cy, outerR, endDeg);
  const p3 = polarToCartesian(cx, cy, innerR, endDeg);
  const p4 = polarToCartesian(cx, cy, innerR, startDeg);
  const largeArc = Math.abs(endDeg - startDeg) > 180 ? 1 : 0;
  return [
    `M ${p1.x.toFixed(2)} ${p1.y.toFixed(2)}`,
    `A ${outerR} ${outerR} 0 ${largeArc} 1 ${p2.x.toFixed(2)} ${p2.y.toFixed(2)}`,
    `L ${p3.x.toFixed(2)} ${p3.y.toFixed(2)}`,
    `A ${innerR} ${innerR} 0 ${largeArc} 0 ${p4.x.toFixed(2)} ${p4.y.toFixed(2)}`,
    'Z'
  ].join(' ');
}

export default function StadiumBowlMap({ seats, tiers, selectedIds, onToggleSeat }) {
  const [activeZone, setActiveZone] = useState('PIT');
  const [zoomScale, setZoomScale] = useState(1);

  const seatMap = useMemo(() => {
    const byRow = new Map();
    for (const s of seats) {
      if (!byRow.has(s.rowLabel)) byRow.set(s.rowLabel, []);
      byRow.get(s.rowLabel).push(s);
    }
    for (const arr of byRow.values()) {
      arr.sort((a, b) => a.seatNumber - b.seatNumber);
    }
    return byRow;
  }, [seats]);

  const tierPrice = useMemo(() => {
    const m = {};
    for (const t of tiers) m[t.ticket_type] = t.price;
    return m;
  }, [tiers]);

  const zoneStats = (rowLbl) => {
    const arr = seatMap.get(rowLbl) || [];
    const open = arr.filter((s) => s.status === 'AVAILABLE').length;
    const selected = arr.filter((s) => selectedIds.includes(s.id)).length;
    return { total: arr.length, open, selected };
  };

  // Strict uniform tier colors for outer bowl wedges so rings never blur visually
  const wedgeStyle = (seat, isZoneFocused) => {
    if (!seat || seat.status !== 'AVAILABLE') {
      return {
        fill: '#181e2c',
        stroke: '#273247',
        text: '#475569',
        disabled: true
      };
    }
    if (selectedIds.includes(seat.id)) {
      return {
        fill: '#f43f5e',
        stroke: '#fecdd3',
        text: '#ffffff',
        disabled: false
      };
    }
    if (seat.ticketType === 'GOLD') {
      return {
        fill: isZoneFocused ? 'rgba(249, 115, 22, 0.30)' : 'rgba(249, 115, 22, 0.16)',
        stroke: isZoneFocused ? '#fb923c' : '#c2410c',
        text: '#ffedd5',
        disabled: false
      };
    }
    return {
      fill: isZoneFocused ? 'rgba(56, 189, 248, 0.25)' : 'rgba(30, 41, 59, 0.85)',
      stroke: isZoneFocused ? '#38bdf8' : '#334155',
      text: '#cbd5e1',
      disabled: false
    };
  };

  const zoneCardStyle = (rowLbl, accentHex, softFill) => {
    const st = zoneStats(rowLbl);
    const isFocused = activeZone === rowLbl;
    const hasSel = st.selected > 0;
    return {
      fill: hasSel ? 'rgba(244, 63, 94, 0.32)' : isFocused ? softFill : 'rgba(15, 23, 42, 0.92)',
      stroke: hasSel ? '#fda4af' : isFocused ? accentHex : '#334155',
      strokeWidth: isFocused || hasSel ? 2.2 : 1.3,
      stats: st
    };
  };

  const cx = 300;
  const cy = 248;

  const level1Seats = seatMap.get('A') || [];
  const level2Seats = seatMap.get('B') || [];

  const zoneTabs = [
    { id: 'PIT', label: 'Stage Pit', row: 'PIT', tier: 'VIP' },
    { id: 'VP', label: 'VIP Bowl', row: 'VP', tier: 'VIP' },
    { id: 'FL', label: 'Fan Zone L', row: 'FL', tier: 'GOLD' },
    { id: 'FR', label: 'Fan Zone R', row: 'FR', tier: 'GOLD' },
    { id: 'VL', label: 'Lounge W', row: 'VL', tier: 'VIP' },
    { id: 'VR', label: 'Lounge E', row: 'VR', tier: 'VIP' },
    { id: 'A', label: 'Level 1 (A)', row: 'A', tier: 'GOLD' },
    { id: 'B', label: 'Level 2 (B)', row: 'B', tier: 'GENERAL' }
  ];

  const zoneSeats = seatMap.get(activeZone) || [];
  const activeMeta = zoneTabs.find((z) => z.id === activeZone) || zoneTabs[0];

  const pit = zoneCardStyle('PIT', '#f43f5e', 'rgba(244, 63, 94, 0.22)');
  const vp = zoneCardStyle('VP', '#f43f5e', 'rgba(244, 63, 94, 0.20)');
  const fl = zoneCardStyle('FL', '#fb923c', 'rgba(249, 115, 22, 0.22)');
  const fr = zoneCardStyle('FR', '#fb923c', 'rgba(249, 115, 22, 0.22)');
  const vl = zoneCardStyle('VL', '#fbbf24', 'rgba(245, 158, 11, 0.22)');
  const vr = zoneCardStyle('VR', '#fbbf24', 'rgba(245, 158, 11, 0.22)');

  return (
    <div className="w-full flex flex-col items-center space-y-3.5">
      {/* Compact Tier Overview Pills */}
      <div className="flex flex-wrap items-center justify-center gap-2 text-[11px]">
        {tiers.map((t) => (
          <span
            key={t.ticket_type}
            className="px-2.5 py-1 rounded-full bg-[var(--bg-elevated)] border border-[var(--border-subtle)] font-bold"
          >
            {t.ticket_type}: {formatINR(t.price)}{' '}
            <span className="font-mono text-[var(--text-muted)]">({t.remaining_capacity})</span>
          </span>
        ))}
      </div>

      {/* Crisp High-Contrast Vector Macro Arena Map (Zero Blurred Floor Dots) */}
      <div className="relative w-full max-w-[600px] rounded-2xl bg-[#0b0f19] border border-white/10 overflow-hidden shadow-inner">
        {/* Zoom Controls */}
        <div className="absolute top-2.5 right-2.5 z-10 flex items-center gap-1 bg-slate-900/90 border border-white/15 rounded-full p-1 backdrop-blur-md">
          <button
            type="button"
            aria-label="Zoom out stadium map"
            onClick={() => setZoomScale((z) => Math.max(1, Number((z - 0.2).toFixed(2))))}
            disabled={zoomScale <= 1}
            className="w-6 h-6 rounded-full flex items-center justify-center text-slate-200 hover:bg-white/10 disabled:opacity-35 active:scale-90 transition cursor-pointer"
          >
            <ZoomOut size={13} />
          </button>
          <span className="text-[10px] font-mono font-bold text-slate-300 px-1">
            {Math.round(zoomScale * 100)}%
          </span>
          <button
            type="button"
            aria-label="Zoom in stadium map"
            onClick={() => setZoomScale((z) => Math.min(1.5, Number((z + 0.2).toFixed(2))))}
            disabled={zoomScale >= 1.5}
            className="w-6 h-6 rounded-full flex items-center justify-center text-slate-200 hover:bg-white/10 disabled:opacity-35 active:scale-90 transition cursor-pointer"
          >
            <ZoomIn size={13} />
          </button>
          {zoomScale > 1 && (
            <button
              type="button"
              aria-label="Reset zoom"
              onClick={() => setZoomScale(1)}
              className="w-6 h-6 rounded-full flex items-center justify-center text-amber-300 hover:bg-white/10 active:scale-90 transition cursor-pointer"
            >
              <RotateCcw size={11} />
            </button>
          )}
        </div>

        <div className="overflow-auto p-2 sm:p-3 no-scrollbar">
          <div
            style={{
              transform: `scale(${zoomScale})`,
              transformOrigin: 'center top',
              transition: 'transform 220ms cubic-bezier(0.22, 1, 0.36, 1)'
            }}
          >
            <svg
              viewBox="0 0 600 560"
              shapeRendering="geometricPrecision"
              className="w-full h-auto select-none"
              role="img"
              aria-label="StageDrop Interactive Stadium Blueprint"
            >
              <defs>
                <linearGradient id="stageDeckGrad" x1="0" y1="0" x2="1" y2="0">
                  <stop offset="0%" stopColor="#f43f5e" stopOpacity="0.22" />
                  <stop offset="50%" stopColor="#f97316" stopOpacity="0.28" />
                  <stop offset="100%" stopColor="#f59e0b" stopOpacity="0.22" />
                </linearGradient>
              </defs>

              {/* Ring Labels */}
              <text x="64" y="132" fontSize="10" fontWeight="800" fill="#64748b" letterSpacing="1">LEVEL 2</text>
              <text x="118" y="160" fontSize="10" fontWeight="800" fill="#fb923c" letterSpacing="1">LEVEL 1</text>
              <text x="482" y="160" fontSize="10" fontWeight="800" fill="#fb923c" textAnchor="end" letterSpacing="1">LEVEL 1</text>
              <text x="536" y="132" fontSize="10" fontWeight="800" fill="#64748b" textAnchor="end" letterSpacing="1">LEVEL 2</text>

              {/* Main Stage */}
              <rect x="200" y="18" width="200" height="44" rx="8" fill="url(#stageDeckGrad)" stroke="#fb7185" strokeWidth="1.6" />
              <text x="300" y="45" textAnchor="middle" fontSize="13" fontWeight="900" fill="#ffffff" letterSpacing="4">
                STAGE
              </text>

              {/* Macro Zone: Stage Pit (VIP) */}
              <g onClick={() => setActiveZone('PIT')} className="cursor-pointer">
                <path
                  d="M 232 72 H 368 V 104 L 300 132 L 232 104 Z"
                  fill={pit.fill}
                  stroke={pit.stroke}
                  strokeWidth={pit.strokeWidth}
                />
                <text x="300" y="88" textAnchor="middle" fontSize="9.5" fontWeight="800" fill="#ffe4e6" letterSpacing="0.8">
                  STAGE PIT
                </text>
                <text x="300" y="100" textAnchor="middle" fontSize="8" fontWeight="700" fill="#fda4af">
                  {pit.stats.open} open · VIP
                </text>
              </g>

              {/* Runway Wings + C Stage */}
              <path d="M 232 110 L 285 138 L 285 152 L 222 122 Z" fill="#1e293b" stroke="#64748b" strokeWidth="1.1" />
              <path d="M 368 110 L 315 138 L 315 152 L 378 122 Z" fill="#1e293b" stroke="#64748b" strokeWidth="1.1" />
              <rect x="272" y="150" width="56" height="24" rx="5" fill="#1e293b" stroke="#f59e0b" strokeWidth="1.4" />
              <text x="300" y="166" textAnchor="middle" fontSize="8.5" fontWeight="800" fill="#fcd34d" letterSpacing="0.5">
                C STAGE
              </text>

              {/* Macro Zone: Fan Zone Left (GOLD) */}
              <g onClick={() => setActiveZone('FL')} className="cursor-pointer">
                <path
                  d="M 180 86 H 224 V 116 L 266 138 V 184 H 204 V 162 H 180 Z"
                  fill={fl.fill}
                  stroke={fl.stroke}
                  strokeWidth={fl.strokeWidth}
                />
                <text x="215" y="140" textAnchor="middle" fontSize="8.5" fontWeight="800" fill="#ffedd5">
                  FAN ZONE L
                </text>
                <text x="215" y="154" textAnchor="middle" fontSize="8" fontWeight="700" fill="#fdba74">
                  {fl.stats.open} open
                </text>
              </g>

              {/* Macro Zone: Fan Zone Right (GOLD) */}
              <g onClick={() => setActiveZone('FR')} className="cursor-pointer">
                <path
                  d="M 376 86 H 420 V 162 H 396 V 184 H 334 V 138 L 376 116 Z"
                  fill={fr.fill}
                  stroke={fr.stroke}
                  strokeWidth={fr.strokeWidth}
                />
                <text x="385" y="140" textAnchor="middle" fontSize="8.5" fontWeight="800" fill="#ffedd5">
                  FAN ZONE R
                </text>
                <text x="385" y="154" textAnchor="middle" fontSize="8" fontWeight="700" fill="#fdba74">
                  {fr.stats.open} open
                </text>
              </g>

              {/* Macro Zone: VIP Lounge West */}
              <g onClick={() => setActiveZone('VL')} className="cursor-pointer">
                <rect
                  x="156"
                  y="168"
                  width="36"
                  height="96"
                  rx="7"
                  fill={vl.fill}
                  stroke={vl.stroke}
                  strokeWidth={vl.strokeWidth}
                />
                <text x="174" y="212" textAnchor="middle" fontSize="8" fontWeight="800" fill="#fef3c7" transform="rotate(-90 174 212)">
                  VIP WEST · {vl.stats.open}
                </text>
              </g>

              {/* Macro Zone: VIP Lounge East */}
              <g onClick={() => setActiveZone('VR')} className="cursor-pointer">
                <rect
                  x="408"
                  y="168"
                  width="36"
                  height="96"
                  rx="7"
                  fill={vr.fill}
                  stroke={vr.stroke}
                  strokeWidth={vr.strokeWidth}
                />
                <text x="426" y="212" textAnchor="middle" fontSize="8" fontWeight="800" fill="#fef3c7" transform="rotate(90 426 212)">
                  VIP EAST · {vr.stats.open}
                </text>
              </g>

              {/* Macro Zone: VIP Center Semicircular Bowl */}
              <g onClick={() => setActiveZone('VP')} className="cursor-pointer">
                <path
                  d="M 200 192 H 400 A 100 94 0 0 1 200 192 Z"
                  fill={vp.fill}
                  stroke={vp.stroke}
                  strokeWidth={vp.strokeWidth}
                />
                <text x="300" y="226" textAnchor="middle" fontSize="11" fontWeight="900" fill="#ffe4e6" letterSpacing="1.5">
                  VIP CENTER BOWL
                </text>
                <text x="300" y="244" textAnchor="middle" fontSize="9.5" fontWeight="700" fill="#fda4af">
                  {vp.stats.open} seats open · Select below
                </text>
              </g>

              {/* Level 1 Inner Ring Stands (A1..A16) — Sunset-Amber Tier */}
              {level1Seats.map((seat, idx) => {
                const total = Math.max(1, level1Seats.length);
                const span = 196 / total;
                const gap = 1.6;
                const startDeg = -8 + idx * span + gap / 2;
                const endDeg = -8 + (idx + 1) * span - gap / 2;
                const midDeg = (startDeg + endDeg) / 2;
                const pathD = buildWedgePath(cx, cy, 166, 210, startDeg, endDeg);
                const labelPos = polarToCartesian(cx, cy, 188, midDeg);
                const st = wedgeStyle(seat, activeZone === 'A');
                return (
                  <g
                    key={seat.id}
                    onClick={() => {
                      setActiveZone('A');
                      if (!st.disabled) onToggleSeat(seat);
                    }}
                    className={st.disabled ? 'cursor-not-allowed' : 'cursor-pointer'}
                  >
                    <title>{`Stand ${seat.label} (Level 1 · ${seat.ticketType}) · ${seat.status} · ${formatINR(seat.price)}`}</title>
                    <path
                      d={pathD}
                      fill={st.fill}
                      stroke={st.stroke}
                      strokeWidth={selectedIds.includes(seat.id) ? 2.2 : 1.1}
                    />
                    <text
                      x={labelPos.x}
                      y={labelPos.y + 3.2}
                      textAnchor="middle"
                      fontSize="9"
                      fontWeight="800"
                      fill={st.text}
                      pointerEvents="none"
                    >
                      {seat.status !== 'AVAILABLE' ? '×' : seat.label}
                    </text>
                  </g>
                );
              })}

              {/* Level 2 Outer Ring Stands (B1..B24) — Slate-Sky Tier */}
              {level2Seats.map((seat, idx) => {
                const total = Math.max(1, level2Seats.length);
                const span = 208 / total;
                const gap = 1.3;
                const startDeg = -14 + idx * span + gap / 2;
                const endDeg = -14 + (idx + 1) * span - gap / 2;
                const midDeg = (startDeg + endDeg) / 2;
                const pathD = buildWedgePath(cx, cy, 226, 278, startDeg, endDeg);
                const labelPos = polarToCartesian(cx, cy, 252, midDeg);
                const st = wedgeStyle(seat, activeZone === 'B');
                return (
                  <g
                    key={seat.id}
                    onClick={() => {
                      setActiveZone('B');
                      if (!st.disabled) onToggleSeat(seat);
                    }}
                    className={st.disabled ? 'cursor-not-allowed' : 'cursor-pointer'}
                  >
                    <title>{`Stand ${seat.label} (Level 2 · ${seat.ticketType}) · ${seat.status} · ${formatINR(seat.price)}`}</title>
                    <path
                      d={pathD}
                      fill={st.fill}
                      stroke={st.stroke}
                      strokeWidth={selectedIds.includes(seat.id) ? 2.2 : 1.0}
                    />
                    <text
                      x={labelPos.x}
                      y={labelPos.y + 3}
                      textAnchor="middle"
                      fontSize="8.5"
                      fontWeight="700"
                      fill={st.text}
                      pointerEvents="none"
                    >
                      {seat.status !== 'AVAILABLE' ? '×' : seat.label}
                    </text>
                  </g>
                );
              })}
            </svg>
          </div>
        </div>

        {/* Crisp Arena Legend */}
        <div className="px-3 py-2.5 border-t border-white/10 bg-slate-900/70 flex flex-wrap items-center justify-center gap-4 text-[10px] font-bold tracking-wider uppercase text-slate-300">
          <span className="inline-flex items-center gap-1">
            <Footprints size={11} className="text-rose-400" /> VIP Pit &amp; Lounges
          </span>
          <span className="inline-flex items-center gap-1">
            <Armchair size={11} className="text-orange-400" /> Gold Fan Zones &amp; Level 1
          </span>
          <span className="inline-flex items-center gap-1">
            <Accessibility size={11} className="text-sky-400" /> Level 2 &amp; Accessible
          </span>
        </div>
      </div>

      {/* Micro Seat Picker Tray for Focused Section */}
      <div className="w-full max-w-[600px] rounded-2xl p-3 sm:p-4 bg-[var(--bg-elevated)]/65 border border-[var(--border-subtle)] space-y-3">
        <div className="flex items-center gap-1.5 overflow-x-auto no-scrollbar pb-0.5">
          {zoneTabs.map((z) => {
            const openCnt = zoneStats(z.row).open;
            return (
              <button
                key={z.id}
                type="button"
                onClick={() => setActiveZone(z.id)}
                className={`px-3 py-1.5 rounded-xl text-[11px] font-bold shrink-0 border transition-all active:scale-95 cursor-pointer ${
                  activeZone === z.id
                    ? 'bg-[var(--accent-soft)] text-[var(--accent-bright)] border-rose-500/45 shadow-sm'
                    : 'bg-[var(--bg-surface)] text-[var(--text-secondary)] border-[var(--border-subtle)] hover:border-[var(--border-strong)]'
                }`}
              >
                {z.label} ({openCnt})
              </button>
            );
          })}
        </div>

        <div className="flex items-center justify-between text-[11px] px-0.5">
          <span className="font-bold text-[var(--text-primary)]">
            {activeMeta.label} · {activeMeta.tier}
          </span>
          <span className="font-mono font-bold text-[var(--accent-bright)]">
            {formatINR(tierPrice[activeMeta.tier] || '0')} / seat
          </span>
        </div>

        <div className="flex flex-wrap gap-1.5 justify-center">
          {zoneSeats.map((seat) => {
            const isSel = selectedIds.includes(seat.id);
            const isOccupied = seat.status !== 'AVAILABLE';
            return (
              <button
                key={seat.id}
                type="button"
                disabled={isOccupied}
                onClick={() => onToggleSeat(seat)}
                className={`min-w-[44px] h-9 px-2.5 rounded-xl border text-xs font-mono font-bold transition-all active:scale-95 cursor-pointer ${
                  isOccupied
                    ? 'border-[var(--border-subtle)] bg-[var(--bg-surface)]/40 text-[var(--text-muted)] opacity-50 cursor-not-allowed'
                    : isSel
                    ? 'border-rose-300 bg-rose-500 text-white shadow-[0_0_10px_rgba(244,63,94,0.45)]'
                    : seat.isBestSeat
                    ? 'border-amber-400/75 bg-amber-500/10 text-[var(--text-primary)] hover:border-amber-300'
                    : 'border-[var(--border-strong)] bg-[var(--bg-surface)] text-[var(--text-primary)] hover:border-rose-400'
                }`}
              >
                {seat.seatKind === 'ACCESSIBLE' ? `♿ ${seat.label}` : seat.label}
              </button>
            );
          })}
        </div>
      </div>
    </div>
  );
}
