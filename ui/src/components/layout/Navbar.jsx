import React, { useEffect, useRef, useState } from 'react';
import {
  Check,
  ChevronDown,
  Compass,
  LogOut,
  Monitor,
  Moon,
  ShieldCheck,
  SlidersHorizontal,
  Sun,
  Ticket
} from 'lucide-react';

export default function Navbar({
  activeTab,
  setActiveTab,
  users,
  selectedUser,
  onSelectUser,
  themeMode,
  onChangeTheme,
  apiOnline,
  passesCount,
  isAdmin,
  onRequestAdminLogin,
  onLogoutAdmin
}) {
  const [profileOpen, setProfileOpen] = useState(false);
  const profileRef = useRef(null);

  useEffect(() => {
    const onOutside = (e) => {
      if (profileRef.current && !profileRef.current.contains(e.target)) {
        setProfileOpen(false);
      }
    };
    const onKey = (e) => {
      if (e.key === 'Escape') setProfileOpen(false);
    };
    document.addEventListener('mousedown', onOutside);
    document.addEventListener('keydown', onKey);
    return () => {
      document.removeEventListener('mousedown', onOutside);
      document.removeEventListener('keydown', onKey);
    };
  }, []);

  const navItems = [
    { id: 'discover', label: 'Discover', icon: Compass },
    { id: 'passes', label: `My Passes${passesCount > 0 ? ` (${passesCount})` : ''}`, icon: Ticket }
  ];
  if (isAdmin) {
    navItems.push({ id: 'admin', label: 'Admin', icon: SlidersHorizontal });
  }

  const themeOptions = [
    { id: 'system', icon: Monitor, label: 'System', title: 'System Theme' },
    { id: 'light', icon: Sun, label: 'Light', title: 'Light Mode' },
    { id: 'dark', icon: Moon, label: 'Dark', title: 'Dark Mode' }
  ];

  const activeBuyer = users.find((u) => u.id === selectedUser) || users[0] || { id: selectedUser, name: 'Buyer' };
  const initial = (activeBuyer.name || 'U').trim().charAt(0).toUpperCase();

  return (
    <header className="sticky top-0 z-40 border-b border-[var(--border-subtle)] bg-[var(--bg-nav)] backdrop-blur-md">
      <div className="max-w-5xl mx-auto px-3 sm:px-6 py-2.5 sm:py-3 flex items-center justify-between gap-2.5 sm:gap-3">
        {/* Brand Logo */}
        <button
          type="button"
          onClick={() => {
            setActiveTab('discover');
            window.scrollTo({ top: 0, behavior: 'smooth' });
          }}
          className="flex items-center gap-2.5 text-left cursor-pointer group active:scale-[0.97] transition-transform"
        >
          <svg
            width="34"
            height="34"
            viewBox="0 0 36 36"
            fill="none"
            aria-label="StageDrop Logo"
            className="transition-transform group-hover:scale-105 shrink-0"
          >
            <defs>
              <linearGradient id="sdGrad" x1="0" y1="0" x2="36" y2="36" gradientUnits="userSpaceOnUse">
                <stop offset="0%" stopColor="#f43f5e" />
                <stop offset="100%" stopColor="#f97316" />
              </linearGradient>
            </defs>
            <rect width="36" height="36" rx="10" fill="url(#sdGrad)" />
            <path
              d="M19.5 8L11.5 19.5H17.5L16 28L24.5 16H18.5L19.5 8Z"
              fill="#ffffff"
              stroke="#ffffff"
              strokeWidth="1"
              strokeLinejoin="round"
            />
          </svg>
          <div>
            <div className="font-extrabold text-base tracking-tight leading-none">StageDrop</div>
            <div className="mt-1 flex items-center gap-1.5 text-[11px] text-[var(--text-muted)] font-medium">
              <span
                className={`w-1.5 h-1.5 rounded-full ${
                  apiOnline ? 'bg-sky-400 animate-pulse' : 'bg-rose-500'
                }`}
              />
              {apiOnline ? 'Tickets Live' : 'Be Right Back'}
            </div>
          </div>
        </button>

        {/* Desktop Navigation Links */}
        <nav className="hidden sm:flex items-center gap-1.5">
          {navItems.map((item) => {
            const Icon = item.icon;
            const active = activeTab === item.id;
            return (
              <button
                key={item.id}
                onClick={() => setActiveTab(item.id)}
                className={`inline-flex items-center gap-1.5 px-3 py-1.5 rounded-xl text-xs font-semibold border transition-all active:scale-[0.97] shrink-0 cursor-pointer ${
                  active
                    ? 'bg-[var(--accent-soft)] text-[var(--accent-bright)] border-rose-500/35'
                    : 'bg-transparent text-[var(--text-secondary)] border-transparent hover:bg-[var(--bg-elevated)]'
                }`}
              >
                <Icon size={14} />
                {item.label}
              </button>
            );
          })}
        </nav>

        {/* Right Controls: Desktop Inline Theme + Unified Profile Dropdown (with 4th Admin Member & Logout) */}
        <div className="flex items-center gap-2">
          <div className="hidden sm:flex items-center gap-0.5 p-1 rounded-xl bg-[var(--bg-elevated)] border border-[var(--border-subtle)]">
            {themeOptions.map((opt) => {
              const Icon = opt.icon;
              const active = themeMode === opt.id;
              return (
                <button
                  key={opt.id}
                  onClick={() => onChangeTheme(opt.id)}
                  title={opt.title}
                  className={`p-1.5 rounded-lg transition-all active:scale-95 cursor-pointer ${
                    active
                      ? 'bg-[var(--bg-surface)] text-[var(--text-primary)] shadow-sm'
                      : 'text-[var(--text-muted)] hover:text-[var(--text-primary)]'
                  }`}
                >
                  <Icon size={13} />
                </button>
              );
            })}
          </div>

          <div ref={profileRef} className="relative">
            <button
              type="button"
              aria-label="Open User Profile and Theme Menu"
              aria-expanded={profileOpen}
              onClick={() => setProfileOpen((v) => !v)}
              className={`inline-flex items-center gap-2 px-2.5 py-1.5 rounded-xl text-xs font-semibold border transition-all active:scale-[0.97] cursor-pointer ${
                profileOpen
                  ? 'bg-[var(--bg-surface)] border-[var(--accent)] ring-2 ring-rose-500/20 text-[var(--text-primary)] shadow-sm'
                  : isAdmin
                  ? 'bg-[var(--warning-soft)] border-amber-500/40 text-[var(--text-primary)]'
                  : 'bg-[var(--bg-elevated)] border-[var(--border-subtle)] hover:border-[var(--border-strong)] text-[var(--text-primary)]'
              }`}
            >
              {isAdmin ? (
                <span className="w-6 h-6 rounded-full bg-gradient-to-br from-amber-500 to-rose-500 text-white flex items-center justify-center shrink-0">
                  <ShieldCheck size={13} />
                </span>
              ) : (
                <span className="w-6 h-6 rounded-full bg-gradient-to-br from-rose-500 to-orange-500 text-white text-[11px] font-extrabold flex items-center justify-center shrink-0">
                  {initial}
                </span>
              )}
              <span className="hidden xs:inline sm:inline max-w-[115px] truncate">
                {isAdmin ? 'Admin' : activeBuyer.name}
              </span>
              <ChevronDown
                size={14}
                className={`text-[var(--text-muted)] transition-transform duration-200 ${profileOpen ? 'rotate-180 text-[var(--accent-bright)]' : ''}`}
              />
            </button>

            {profileOpen && (
              <div className="animate-dropdown-pop absolute right-0 mt-1.5 z-50 w-64 rounded-2xl bg-[var(--bg-surface)] border border-[var(--border-strong)] shadow-2xl p-2 space-y-2 backdrop-blur-xl">
                <div className="px-2.5 pt-1 text-[10px] font-bold uppercase tracking-wider text-[var(--text-muted)]">
                  Switch Account
                </div>

                <div className="space-y-1">
                  {users.map((u) => {
                    const isSelected = !isAdmin && u.id === selectedUser;
                    const uInit = (u.name || 'U').trim().charAt(0).toUpperCase();
                    return (
                      <button
                        key={u.id}
                        type="button"
                        onClick={() => {
                          setProfileOpen(false);
                          if (isAdmin) {
                            onLogoutAdmin(u.id);
                          } else {
                            onSelectUser(u.id);
                          }
                        }}
                        className={`w-full flex items-center gap-2.5 px-2.5 py-2 rounded-xl text-left transition-all active:scale-[0.98] cursor-pointer ${
                          isSelected
                            ? 'bg-[var(--accent-soft)] text-[var(--accent-bright)]'
                            : 'text-[var(--text-primary)] hover:bg-[var(--bg-elevated)]'
                        }`}
                      >
                        <span className="w-6 h-6 rounded-full bg-gradient-to-br from-rose-500 to-orange-500 text-white text-[10px] font-extrabold flex items-center justify-center shrink-0">
                          {uInit}
                        </span>
                        <div className="min-w-0 flex-1">
                          <div className={`text-xs truncate ${isSelected ? 'font-bold' : 'font-semibold'}`}>
                            {u.name}
                          </div>
                          {u.email && (
                            <div className="text-[10px] text-[var(--text-muted)] truncate">{u.email}</div>
                          )}
                        </div>
                        {isSelected && <Check size={14} className="text-[var(--accent-bright)] shrink-0" />}
                      </button>
                    );
                  })}

                  {/* 4th Member: Password-Authenticated Admin */}
                  <button
                    type="button"
                    onClick={() => {
                      setProfileOpen(false);
                      if (isAdmin) {
                        setActiveTab('admin');
                      } else {
                        onRequestAdminLogin();
                      }
                    }}
                    className={`w-full flex items-center gap-2.5 px-2.5 py-2 rounded-xl text-left border transition-all active:scale-[0.98] cursor-pointer ${
                      isAdmin
                        ? 'bg-[var(--warning-soft)] border-amber-500/40 text-[var(--text-primary)]'
                        : 'border-dashed border-[var(--border-strong)] text-[var(--text-primary)] hover:bg-[var(--bg-elevated)]'
                    }`}
                  >
                    <span className="w-6 h-6 rounded-full bg-gradient-to-br from-amber-500 to-rose-500 text-white flex items-center justify-center shrink-0">
                      <ShieldCheck size={12} />
                    </span>
                    <div className="min-w-0 flex-1">
                      <div className="text-xs font-bold flex items-center gap-1.5">
                        <span>Admin</span>
                        <span className="px-1.5 py-0.5 rounded text-[9px] font-mono bg-[var(--bg-elevated)] text-[var(--warning)]">
                          {isAdmin ? 'UNLOCKED' : 'PASSWORD'}
                        </span>
                      </div>
                      <div className="text-[10px] text-[var(--text-muted)] truncate">
                        Load simulator
                      </div>
                    </div>
                    {isAdmin && <Check size={14} className="text-[var(--warning)] shrink-0" />}
                  </button>
                </div>

                {/* Explicit Admin Logout Button when Admin session is active */}
                {isAdmin && (
                  <div className="pt-1 border-t border-[var(--border-subtle)]">
                    <button
                      type="button"
                      onClick={() => {
                        setProfileOpen(false);
                        onLogoutAdmin();
                      }}
                      className="w-full flex items-center justify-center gap-1.5 px-3 py-2 rounded-xl text-xs font-bold text-[var(--danger)] bg-[var(--danger-soft)] hover:opacity-90 active:scale-[0.98] transition cursor-pointer"
                    >
                      <LogOut size={13} /> Logout Admin
                    </button>
                  </div>
                )}

                {/* Mobile-Embedded Theme Selector inside Profile Dropdown */}
                <div className="sm:hidden pt-2 border-t border-[var(--border-subtle)] space-y-1.5 px-1 pb-1">
                  <div className="px-1.5 text-[10px] font-bold uppercase tracking-wider text-[var(--text-muted)]">
                    Appearance
                  </div>
                  <div className="grid grid-cols-3 gap-1 p-1 rounded-xl bg-[var(--bg-elevated)] border border-[var(--border-subtle)]">
                    {themeOptions.map((opt) => {
                      const Icon = opt.icon;
                      const active = themeMode === opt.id;
                      return (
                        <button
                          key={opt.id}
                          type="button"
                          onClick={() => onChangeTheme(opt.id)}
                          className={`flex items-center justify-center gap-1 py-1.5 rounded-lg text-[11px] font-semibold transition-all active:scale-95 cursor-pointer ${
                            active
                              ? 'bg-[var(--bg-surface)] text-[var(--text-primary)] shadow-sm'
                              : 'text-[var(--text-muted)] hover:text-[var(--text-primary)]'
                          }`}
                        >
                          <Icon size={12} />
                          <span>{opt.label}</span>
                        </button>
                      );
                    })}
                  </div>
                </div>
              </div>
            )}
          </div>
        </div>
      </div>
    </header>
  );
}
