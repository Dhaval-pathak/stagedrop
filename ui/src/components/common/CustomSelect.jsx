import React, { useState, useRef, useEffect } from 'react';
import { ChevronDown, Check } from 'lucide-react';

/**
 * Accessible themed dropdown replacing browser-native <select> elements across Dark & Light modes.
 */
export default function CustomSelect({
  value,
  onChange,
  options = [],
  ariaLabel,
  icon: Icon,
  placeholder = 'Select...',
  align = 'left',
  fullWidth = false,
  compact = false
}) {
  const [open, setOpen] = useState(false);
  const rootRef = useRef(null);

  useEffect(() => {
    if (!open) return;
    const handleOutside = (e) => {
      if (rootRef.current && !rootRef.current.contains(e.target)) {
        setOpen(false);
      }
    };
    const handleKey = (e) => {
      if (e.key === 'Escape') setOpen(false);
    };
    document.addEventListener('mousedown', handleOutside);
    document.addEventListener('keydown', handleKey);
    return () => {
      document.removeEventListener('mousedown', handleOutside);
      document.removeEventListener('keydown', handleKey);
    };
  }, [open]);

  const selectedOpt = options.find((o) => String(o.value) === String(value));

  return (
    <div ref={rootRef} className={`relative ${fullWidth ? 'w-full' : 'inline-block'}`}>
      <button
        type="button"
        aria-label={ariaLabel}
        aria-haspopup="listbox"
        aria-expanded={open}
        onClick={() => setOpen((prev) => !prev)}
        className={`${fullWidth ? 'w-full' : ''} flex items-center justify-between gap-2 ${
          compact ? 'px-2.5 py-1.5' : 'px-3 py-2'
        } rounded-xl text-xs font-semibold bg-[var(--bg-elevated)] text-[var(--text-primary)] border transition-all active:scale-[0.98] outline-none cursor-pointer ${
          open
            ? 'border-[var(--accent)] ring-2 ring-rose-500/20'
            : 'border-[var(--border-subtle)] hover:border-[var(--border-strong)] hover:bg-[var(--bg-hover)]'
        }`}
      >
        <span className="flex items-center gap-2 min-w-0">
          {selectedOpt?.badge ? (
            <span className="w-5 h-5 rounded-full bg-gradient-to-br from-rose-500 to-orange-500 text-white text-[10px] font-extrabold flex items-center justify-center shrink-0">
              {selectedOpt.badge}
            </span>
          ) : Icon ? (
            <Icon size={13} className="text-[var(--accent-bright)] shrink-0" />
          ) : null}
          <span className="truncate">{selectedOpt ? selectedOpt.label : placeholder}</span>
        </span>
        <ChevronDown
          size={14}
          className={`text-[var(--text-muted)] shrink-0 transition-transform duration-150 ${open ? 'rotate-180 text-[var(--accent-bright)]' : ''}`}
        />
      </button>

      {open && (
        <div
          role="listbox"
          aria-label={ariaLabel}
          className={`animate-dropdown-pop absolute ${align === 'right' ? 'right-0' : 'left-0'} mt-1.5 min-w-full w-max max-w-[260px] max-h-64 overflow-y-auto z-50 rounded-xl bg-[var(--bg-surface)] border border-[var(--border-strong)] shadow-2xl p-1.5 space-y-0.5`}
        >
          {options.map((opt) => {
            const isSelected = String(opt.value) === String(value);
            return (
              <button
                key={String(opt.value)}
                type="button"
                role="option"
                aria-selected={isSelected}
                onClick={() => {
                  onChange(opt.value);
                  setOpen(false);
                }}
                className={`w-full flex items-center justify-between gap-2.5 px-2.5 py-2 rounded-lg text-left text-xs transition cursor-pointer ${
                  isSelected
                    ? 'bg-[var(--accent-soft)] text-[var(--accent-bright)] font-bold'
                    : 'text-[var(--text-primary)] hover:bg-[var(--bg-elevated)] font-medium'
                }`}
              >
                <span className="flex items-center gap-2 min-w-0">
                  {opt.badge && (
                    <span className="w-5 h-5 rounded-full bg-gradient-to-br from-rose-500 to-orange-500 text-white text-[10px] font-extrabold flex items-center justify-center shrink-0">
                      {opt.badge}
                    </span>
                  )}
                  <span className="min-w-0">
                    <div className="truncate">{opt.label}</div>
                    {opt.subtitle && (
                      <div className="text-[10px] text-[var(--text-muted)] font-normal truncate">
                        {opt.subtitle}
                      </div>
                    )}
                  </span>
                </span>
                {isSelected && <Check size={13} className="text-[var(--accent-bright)] shrink-0" />}
              </button>
            );
          })}
        </div>
      )}
    </div>
  );
}
