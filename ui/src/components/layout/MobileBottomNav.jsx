import React from 'react';
import { Activity, Compass, Search, SlidersHorizontal, Ticket } from 'lucide-react';

export default function MobileBottomNav({
  activeNavId,
  setActiveTab,
  setMobileNavSection,
  passesCount,
  isAdmin,
  onSearchJump,
  onDiscoverJump
}) {
  const items = [
    { id: 'discover', label: 'Discover', icon: Compass },
    { id: 'passes', label: 'Passes', icon: Ticket, badge: passesCount },
    { id: 'search', label: 'Search', icon: Search, isSearch: true }
  ];

  if (isAdmin) {
    items.push({ id: 'admin', label: 'Admin', icon: SlidersHorizontal });
  }

  items.push({ id: 'telemetry', label: 'Metrics', icon: Activity });

  return (
    <div className="sm:hidden fixed bottom-4 inset-x-0 z-40 flex justify-center px-3 pointer-events-none">
      {/* 1px Coral -> Sunset -> Amber Prism Rim */}
      <div
        className="pointer-events-auto w-full max-w-[382px] p-[1px] rounded-full shadow-[0_16px_42px_rgba(0,0,0,0.52),0_0_24px_rgba(244,63,94,0.16)]"
        style={{
          background:
            'linear-gradient(110deg, rgba(244, 63, 94, 0.52) 0%, rgba(249, 115, 22, 0.36) 50%, rgba(245, 158, 11, 0.45) 100%)'
        }}
      >
        <nav
          aria-label="Mobile Navigation"
          style={{
            backgroundColor: 'rgba(15, 13, 20, 0.82)',
            backdropFilter: 'blur(24px) saturate(160%)',
            WebkitBackdropFilter: 'blur(24px) saturate(160%)',
            boxShadow: 'inset 0 1px 0 rgba(255, 255, 255, 0.16)'
          }}
          className="w-full h-[64px] p-1.5 rounded-full flex items-center justify-between gap-0.5"
        >
          {items.map((item) => {
            const Icon = item.icon;
            const active = activeNavId === item.id;
            return (
              <button
                key={item.id}
                type="button"
                onClick={() => {
                  if (item.isSearch) {
                    setMobileNavSection('search');
                    onSearchJump();
                  } else if (item.id === 'discover') {
                    setMobileNavSection('discover');
                    onDiscoverJump();
                  } else {
                    setMobileNavSection(item.id);
                    setActiveTab(item.id);
                    window.scrollTo({ top: 0, behavior: 'smooth' });
                  }
                }}
                style={
                  active
                    ? {
                        background:
                          'linear-gradient(135deg, rgba(244, 63, 94, 0.30) 0%, rgba(249, 115, 22, 0.22) 100%)',
                        boxShadow: 'inset 0 1px 0 rgba(255, 255, 255, 0.24)'
                      }
                    : undefined
                }
                className={`relative flex-1 h-full rounded-full flex flex-col items-center justify-center gap-0.5 transition-all duration-200 active:scale-95 cursor-pointer select-none ${
                  active ? 'text-white' : 'text-zinc-400 hover:text-zinc-200'
                }`}
              >
                <span className="relative flex items-center justify-center">
                  <Icon
                    size={18}
                    strokeWidth={active ? 2.25 : 1.9}
                    className={active ? 'text-rose-300' : undefined}
                  />
                  {item.badge > 0 && (
                    <span className="absolute -top-1 -right-2.5 min-w-[15px] h-[15px] px-1 rounded-full bg-gradient-to-r from-rose-500 to-orange-500 text-white text-[9px] font-extrabold leading-none flex items-center justify-center shadow">
                      {item.badge}
                    </span>
                  )}
                </span>
                <span
                  className={`text-[10px] leading-none tracking-tight ${
                    active ? 'font-bold text-white' : 'font-medium'
                  }`}
                >
                  {item.label}
                </span>
                {active && (
                  <span className="absolute bottom-1 w-4 h-[2.5px] rounded-full bg-gradient-to-r from-rose-400 via-orange-400 to-amber-400 shadow-[0_0_8px_rgba(244,63,94,0.8)]" />
                )}
              </button>
            );
          })}
        </nav>
      </div>
    </div>
  );
}
