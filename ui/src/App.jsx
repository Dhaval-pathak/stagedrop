import React, { useState, useEffect, useMemo, useRef, lazy, Suspense } from 'react';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import {
  Search,
  MapPin,
  CheckCircle2,
  AlertCircle,
  ShieldCheck,
  Wrench,
  RefreshCw,
  ArrowUpDown,
  ChevronRight,
  ChevronLeft,
  Radio,
  Database
} from 'lucide-react';
import Navbar from './components/layout/Navbar';
import MobileBottomNav from './components/layout/MobileBottomNav';
import SpotlightCarousel from './components/events/SpotlightCarousel';
import EventCard from './components/events/EventCard';
import FloatingTelemetry, { ArchitectureOverview } from './components/ops/FloatingTelemetry';
import TelemetryView from './components/ops/TelemetryView';
import SeatMapModal from './components/booking/SeatMapModal';
import HoldCard from './components/passes/HoldCard';
import PassDetailModal, { QrStub } from './components/passes/PassDetailModal';
import CustomSelect from './components/common/CustomSelect';
import AdminLoginModal from './components/ops/AdminLoginModal';
import {
  ACTIVE_TAB_KEY,
  API_BASE,
  adminAuthHeaders,
  clearAdminSession,
  fetchJSON,
  formatINR,
  getAdminToken
} from './lib/api';

const AdminView = lazy(() => import('./components/ops/AdminView'));

export default function App() {
  const queryClient = useQueryClient();

  const [selectedUser, setSelectedUser] = useState(() => localStorage.getItem('stagedrop_user') || 'usr_alice');
  const [isAdmin, setIsAdmin] = useState(() => Boolean(getAdminToken()));
  const [adminLoginOpen, setAdminLoginOpen] = useState(false);
  const [activeTab, setActiveTab] = useState(() => {
    const saved = localStorage.getItem(ACTIVE_TAB_KEY);
    if (saved === 'admin' && getAdminToken()) return 'admin';
    return 'discover';
  });
  const [mobileNavSection, setMobileNavSection] = useState('discover');
  const [telemetrySubTab, setTelemetrySubTab] = useState('live');
  const [isMobile, setIsMobile] = useState(() => (typeof window !== 'undefined' ? window.innerWidth < 640 : false));
  const [themeMode, setThemeMode] = useState(() => localStorage.getItem('stagedrop_theme') || 'system');

  const [categoryFilter, setCategoryFilter] = useState('All');
  const [cityFilter, setCityFilter] = useState('All Cities');
  const [sortBy, setSortBy] = useState('soonest');
  const [searchQuery, setSearchQuery] = useState('');
  const [page, setPage] = useState(1);
  const [passesPage, setPassesPage] = useState(1);
  const [seatModalEventId, setSeatModalEventId] = useState(null);
  const [selectedPass, setSelectedPass] = useState(null);
  const [toast, setToast] = useState(null);

  const searchInputRef = useRef(null);
  const filtersRef = useRef(null);

  useEffect(() => {
    localStorage.setItem('stagedrop_user', selectedUser);
  }, [selectedUser]);

  useEffect(() => {
    const onResize = () => setIsMobile(window.innerWidth < 640);
    window.addEventListener('resize', onResize);
    return () => window.removeEventListener('resize', onResize);
  }, []);

  useEffect(() => {
    localStorage.setItem('stagedrop_theme', themeMode);
    const mq = window.matchMedia('(prefers-color-scheme: dark)');
    const apply = () => {
      const resolved = themeMode === 'system' ? (mq.matches ? 'dark' : 'light') : themeMode;
      document.documentElement.setAttribute('data-theme', resolved);
    };
    apply();
    mq.addEventListener('change', apply);
    return () => mq.removeEventListener('change', apply);
  }, [themeMode]);

  const showToast = (msg, type = 'success') => {
    setToast({ msg, type });
    setTimeout(() => setToast(null), 4000);
  };

  const healthQuery = useQuery({
    queryKey: ['health'],
    queryFn: () => fetchJSON(`${API_BASE}/health`),
    refetchInterval: 4000,
    retry: 0
  });

  const apiOnline = Boolean(healthQuery.isSuccess && healthQuery.data?.status === 'ok');
  const isMaintenance = healthQuery.isError || (healthQuery.isFetched && !apiOnline);

  const handleLogoutAdmin = (nextUserId) => {
    clearAdminSession();
    setIsAdmin(false);
    if (nextUserId) {
      setSelectedUser(nextUserId);
    }
    setActiveTab('discover');
    setMobileNavSection('discover');
    if (!nextUserId) {
      window.location.reload();
    } else {
      showToast('Logged out of Admin mode.', 'info');
    }
  };

  useQuery({
    queryKey: ['adminSession', isAdmin],
    queryFn: () => fetchJSON(`${API_BASE}/api/admin/session`, { headers: adminAuthHeaders() }),
    enabled: apiOnline && isAdmin,
    refetchInterval: 30000,
    onSuccess: (data) => {
      if (data && data.authenticated === false) {
        clearAdminSession();
        setIsAdmin(false);
        if (activeTab === 'admin') setActiveTab('discover');
      }
    }
  });

  useEffect(() => {
    if (!isAdmin && activeTab === 'admin') {
      setActiveTab('discover');
    }
  }, [isAdmin, activeTab]);

  useEffect(() => {
    setPassesPage(1);
  }, [selectedUser]);

  useEffect(() => {
    if (activeTab !== 'discover') {
      setMobileNavSection(activeTab);
      return;
    }
    const handleScroll = () => {
      if (!filtersRef.current) return;
      const top = filtersRef.current.getBoundingClientRect().top;
      if (searchQuery.trim().length > 0 || top <= 180) {
        setMobileNavSection('search');
      } else {
        setMobileNavSection('discover');
      }
    };
    window.addEventListener('scroll', handleScroll, { passive: true });
    return () => window.removeEventListener('scroll', handleScroll);
  }, [activeTab, searchQuery]);

  const usersQuery = useQuery({
    queryKey: ['users'],
    queryFn: () => fetchJSON(`${API_BASE}/api/users`),
    enabled: apiOnline,
    placeholderData: [
      { id: 'usr_alice', name: 'Aarav Mehta', email: 'aarav.mehta@stagedrop.in' },
      { id: 'usr_bob', name: 'Rohan Kapoor', email: 'rohan.kapoor@stagedrop.in' },
      { id: 'usr_charlie', name: 'Meera Nair', email: 'meera.nair@stagedrop.in' }
    ]
  });

  const catalogQuery = useQuery({
    queryKey: ['catalog'],
    queryFn: () => fetchJSON(`${API_BASE}/api/catalog`),
    enabled: apiOnline,
    refetchInterval: apiOnline ? 4000 : false
  });

  const reservationsQuery = useQuery({
    queryKey: ['reservations', selectedUser],
    queryFn: () => fetchJSON(`${API_BASE}/api/reservations?userId=${selectedUser}`),
    enabled: apiOnline,
    refetchInterval: apiOnline ? 4000 : false
  });

  const ordersQuery = useQuery({
    queryKey: ['orders', selectedUser],
    queryFn: () => fetchJSON(`${API_BASE}/api/orders?userId=${selectedUser}`),
    enabled: apiOnline,
    refetchInterval: apiOnline ? 4000 : false
  });

  const invalidateAll = () => {
    queryClient.invalidateQueries({ queryKey: ['catalog'] });
    queryClient.invalidateQueries({ queryKey: ['reservations'] });
    queryClient.invalidateQueries({ queryKey: ['orders'] });
  };

  const checkoutMutation = useMutation({
    mutationFn: async (reservationId) => {
      const res = await fetch(`${API_BASE}/api/checkout/${reservationId}`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          userId: selectedUser,
          paymentReference: `pay_${Math.random().toString(36).slice(2, 8)}`,
          idempotencyKey: `chk_${Date.now()}`
        })
      });
      const data = await res.json();
      if (!res.ok) {
        const err = new Error(data.error || 'Checkout failed');
        err.status = res.status;
        throw err;
      }
      return data;
    },
    onSuccess: (data) => {
      showToast(`Confirmed! Your digital pass (${data.orderId}) is ready.`, 'success');
      invalidateAll();
    },
    onError: (err) => {
      if (err.status === 410) {
        showToast("Time's up on that hold — those seats are back up for grabs.", 'error');
      } else {
        showToast(err.message || 'Could not complete checkout right now', 'error');
      }
      invalidateAll();
    }
  });

  const users = usersQuery.data || [];
  const catalog = catalogQuery.data || [];
  const reservations = reservationsQuery.data || [];
  const orders = ordersQuery.data || [];

  const categories = ['All', ...new Set(catalog.map((e) => e.category))];
  const cities = ['All Cities', ...new Set(catalog.map((e) => e.city))];

  const filteredEvents = useMemo(() => {
    const q = searchQuery.trim().toLowerCase();
    const list = catalog.filter((ev) => {
      const matchCat = categoryFilter === 'All' || ev.category === categoryFilter;
      const matchCity = cityFilter === 'All Cities' || ev.city === cityFilter;
      const matchQ = !q || ev.title.toLowerCase().includes(q) || ev.city.toLowerCase().includes(q) || ev.venue.toLowerCase().includes(q);
      return matchCat && matchCity && matchQ;
    });

    return [...list].sort((a, b) => {
      if (sortBy === 'price_asc') return parseFloat(a.lowestPrice) - parseFloat(b.lowestPrice);
      if (sortBy === 'filling') return a.totalRemaining / (a.totalCapacity || 1) - b.totalRemaining / (b.totalCapacity || 1);
      return new Date(a.startsAt).getTime() - new Date(b.startsAt).getTime();
    });
  }, [catalog, categoryFilter, cityFilter, searchQuery, sortBy]);

  useEffect(() => {
    setPage(1);
  }, [categoryFilter, cityFilter, searchQuery, sortBy]);

  const catalogPageSize = isMobile ? 10 : 9;
  const totalPages = Math.max(1, Math.ceil(filteredEvents.length / catalogPageSize));
  const safePage = Math.min(page, totalPages);
  const paginatedEvents = useMemo(
    () => filteredEvents.slice((safePage - 1) * catalogPageSize, safePage * catalogPageSize),
    [filteredEvents, safePage, catalogPageSize]
  );

  const goToPage = (nextPage) => {
    const clamped = Math.max(1, Math.min(totalPages, nextPage));
    setPage(clamped);
    filtersRef.current?.scrollIntoView({ behavior: 'smooth', block: 'start' });
  };

  const handleSearchJump = () => {
    setActiveTab('discover');
    setMobileNavSection('search');
    setTimeout(() => {
      filtersRef.current?.scrollIntoView({ behavior: 'smooth', block: 'start' });
      searchInputRef.current?.focus();
    }, 90);
  };

  const handleDiscoverJump = () => {
    setActiveTab('discover');
    setMobileNavSection('discover');
    window.scrollTo({ top: 0, behavior: 'smooth' });
  };

  const pendingHolds = reservations.filter((r) => r.status === 'PENDING');
  const passPageSize = isMobile ? 4 : 6;
  const totalPassPages = Math.max(1, Math.ceil(orders.length / passPageSize));
  const safePassesPage = Math.min(passesPage, totalPassPages);
  const paginatedOrders = useMemo(
    () => orders.slice((safePassesPage - 1) * passPageSize, safePassesPage * passPageSize),
    [orders, safePassesPage, passPageSize]
  );
  const activeBuyer = users.find((u) => u.id === selectedUser) || { name: selectedUser };

  return (
    <div className="min-h-screen">
      {toast && (
        <div
          className={`fixed bottom-20 sm:bottom-auto sm:top-20 right-4 sm:right-6 left-4 sm:left-auto z-50 flex items-center gap-2.5 px-4 py-3 rounded-xl bg-[var(--bg-surface)] border shadow-2xl text-xs font-semibold pointer-events-none ${
            toast.type === 'error'
              ? 'border-rose-500/60 text-rose-400'
              : toast.type === 'info'
              ? 'border-amber-500/60 text-amber-400'
              : 'border-sky-500/60 text-sky-400'
          }`}
        >
          {toast.type === 'error' ? <AlertCircle size={16} /> : <CheckCircle2 size={16} />}
          <span className="text-[var(--text-primary)]">{toast.msg}</span>
        </div>
      )}

      <Navbar
        activeTab={activeTab}
        setActiveTab={setActiveTab}
        users={users}
        selectedUser={selectedUser}
        onSelectUser={setSelectedUser}
        themeMode={themeMode}
        onChangeTheme={setThemeMode}
        apiOnline={apiOnline}
        passesCount={pendingHolds.length + orders.length}
        isAdmin={isAdmin}
        onRequestAdminLogin={() => setAdminLoginOpen(true)}
        onLogoutAdmin={handleLogoutAdmin}
      />

      <main className="max-w-5xl mx-auto px-3 sm:px-6 py-5 sm:py-7 pb-24 sm:pb-14 space-y-6 sm:space-y-7">
        {isMaintenance ? (
          <section className="max-w-lg mx-auto my-8 sm:my-10 p-7 sm:p-10 rounded-2xl bg-[var(--bg-surface)] border border-[var(--border-subtle)] shadow-xl text-center flex flex-col items-center gap-4">
            <div className="w-14 h-14 rounded-2xl bg-[var(--warning-soft)] text-[var(--warning)] flex items-center justify-center">
              <Wrench size={26} />
            </div>
            <span className="px-3 py-1 rounded-full text-[11px] font-bold bg-[var(--warning-soft)] text-[var(--warning)] tracking-wide">
              WE&apos;LL BE RIGHT BACK
            </span>
            <h1 className="text-xl sm:text-2xl font-extrabold tracking-tight">StageDrop is taking a quick breather</h1>
            <p className="text-xs sm:text-sm text-[var(--text-secondary)] max-w-md leading-relaxed">
              Our booking desk is briefly offline for quick tune-ups. Any tickets you&apos;ve held or passes you&apos;ve booked are completely safe—we&apos;ll reconnect you automatically in a moment.
            </p>
            <button
              onClick={() => healthQuery.refetch()}
              disabled={healthQuery.isFetching}
              className="mt-2 inline-flex items-center gap-2 px-5 py-2.5 rounded-xl text-xs font-semibold bg-gradient-to-r from-rose-500 to-orange-500 text-white hover:opacity-95 transition disabled:opacity-50 cursor-pointer"
            >
              <RefreshCw size={14} className={healthQuery.isFetching ? 'animate-spin' : ''} />
              {healthQuery.isFetching ? 'Reconnecting...' : 'Try Again Now'}
            </button>
          </section>
        ) : (
          <>
            {activeTab === 'discover' && (
              <>
                {/* Auto + Touch/Arrow Spotlight Carousel */}
                <SpotlightCarousel
                  events={catalog}
                  onBook={(id) => setSeatModalEventId(id)}
                />

                {/* Search, City & Category Filters */}
                <section
                  id="catalog-filters"
                  ref={filtersRef}
                  className="scroll-mt-20 rounded-2xl p-4 sm:p-5 bg-[var(--bg-surface)] border border-[var(--border-subtle)] shadow-sm space-y-3.5 sm:space-y-4"
                >
                  <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
                    <div>
                      <h1 className="text-base sm:text-xl font-extrabold tracking-tight">
                        All Live Experiences ({filteredEvents.length})
                      </h1>
                      <p className="text-xs text-[var(--text-secondary)]">
                        Page {safePage} of {totalPages} · Pick a show to explore live seats and instant digital passes.
                      </p>
                    </div>

                    <div className="flex flex-wrap items-center gap-2">
                      <div className="relative w-full sm:w-56">
                        <Search size={14} className="absolute left-3 top-2.5 text-[var(--text-muted)]" />
                        <input
                          ref={searchInputRef}
                          placeholder="Search artist, venue..."
                          value={searchQuery}
                          onChange={(e) => setSearchQuery(e.target.value)}
                          className="pl-8 pr-3 py-2 w-full rounded-xl text-xs bg-[var(--bg-elevated)] text-[var(--text-primary)] border border-[var(--border-subtle)] focus:border-[var(--accent)] outline-none"
                        />
                      </div>

                      <div className="flex-1 sm:flex-none">
                        <CustomSelect
                          ariaLabel="Filter by City"
                          value={cityFilter}
                          onChange={setCityFilter}
                          icon={MapPin}
                          fullWidth
                          options={cities.map((c) => ({ value: c, label: c }))}
                        />
                      </div>

                      <div className="flex-1 sm:flex-none">
                        <CustomSelect
                          ariaLabel="Sort Events"
                          value={sortBy}
                          onChange={setSortBy}
                          icon={ArrowUpDown}
                          align="right"
                          fullWidth
                          options={[
                            { value: 'soonest', label: 'Soonest' },
                            { value: 'price_asc', label: 'Lowest Price' },
                            { value: 'filling', label: 'Filling Fast' }
                          ]}
                        />
                      </div>
                    </div>
                  </div>

                  <div className="flex items-center gap-2 overflow-x-auto no-scrollbar sm:flex-wrap pb-0.5 sm:pb-0">
                    {categories.map((cat) => {
                      const catCount = cat === 'All' ? catalog.length : catalog.filter((c) => c.category === cat).length;
                      return (
                        <button
                          key={cat}
                          onClick={() => setCategoryFilter(cat)}
                          className={`px-3.5 py-1.5 rounded-full text-xs font-semibold transition shrink-0 cursor-pointer ${
                            categoryFilter === cat
                              ? 'bg-[var(--accent)] text-white'
                              : 'bg-[var(--bg-elevated)] text-[var(--text-secondary)] hover:bg-[var(--bg-hover)]'
                          }`}
                        >
                          {cat} ({catCount})
                        </button>
                      );
                    })}
                  </div>
                </section>

                {/* Synced 2-Col Mobile / 3-Col Desktop Poster Grid (9 events per page + Pagination) */}
                {catalogQuery.isPending ? (
                  <section className="grid grid-cols-2 sm:grid-cols-3 gap-3 sm:gap-5">
                    {[1, 2, 3, 4, 5, 6, 7, 8, 9].map((n) => (
                      <div key={n} className="aspect-[3/4] rounded-2xl bg-[var(--bg-surface)] border border-[var(--border-subtle)] animate-pulse" />
                    ))}
                  </section>
                ) : filteredEvents.length === 0 ? (
                  <div className="rounded-2xl p-10 text-center text-xs text-[var(--text-muted)] bg-[var(--bg-surface)] border border-[var(--border-subtle)]">
                    No shows match your filters right now. Try clearing search or selecting All Cities.
                  </div>
                ) : (
                  <div className="space-y-5">
                    <section key={`grid-${safePage}-${catalogPageSize}`} className="animate-page-enter grid grid-cols-2 sm:grid-cols-3 gap-3 sm:gap-5">
                      {paginatedEvents.map((ev) => (
                        <EventCard key={ev.eventId} event={ev} onBook={setSeatModalEventId} />
                      ))}
                    </section>

                    {/* Pagination Bar */}
                    {totalPages > 1 && (
                      <div className="flex flex-wrap items-center justify-between gap-3 pt-2 border-t border-[var(--border-subtle)]">
                        <div className="text-[11px] sm:text-xs text-[var(--text-muted)]">
                          Showing {(safePage - 1) * catalogPageSize + 1}–{Math.min(safePage * catalogPageSize, filteredEvents.length)} of {filteredEvents.length} events
                        </div>

                        <div className="flex items-center gap-1.5 flex-wrap">
                          <button
                            type="button"
                            disabled={safePage <= 1}
                            onClick={() => goToPage(safePage - 1)}
                            className="inline-flex items-center gap-1 px-2.5 py-1.5 rounded-xl text-xs font-semibold bg-[var(--bg-surface)] border border-[var(--border-subtle)] disabled:opacity-40 hover:border-[var(--accent)] active:scale-95 transition cursor-pointer"
                          >
                            <ChevronLeft size={14} /> Prev
                          </button>

                          {Array.from({ length: totalPages }, (_, i) => i + 1).map((pNum) => (
                            <button
                              key={pNum}
                              type="button"
                              onClick={() => goToPage(pNum)}
                              className={`w-8 h-8 rounded-xl text-xs font-bold border active:scale-95 transition cursor-pointer ${
                                pNum === safePage
                                  ? 'bg-[var(--accent)] text-white border-[var(--accent)] shadow-sm'
                                  : 'bg-[var(--bg-surface)] text-[var(--text-secondary)] border-[var(--border-subtle)] hover:border-[var(--border-strong)]'
                              }`}
                            >
                              {pNum}
                            </button>
                          ))}

                          <button
                            type="button"
                            disabled={safePage >= totalPages}
                            onClick={() => goToPage(safePage + 1)}
                            className="inline-flex items-center gap-1 px-2.5 py-1.5 rounded-xl text-xs font-semibold bg-[var(--bg-surface)] border border-[var(--border-subtle)] disabled:opacity-40 hover:border-[var(--accent)] active:scale-95 transition cursor-pointer"
                          >
                            Next <ChevronRight size={14} />
                          </button>
                        </div>
                      </div>
                    )}
                  </div>
                )}
              </>
            )}

            {activeTab === 'passes' && (
              <div className="animate-page-enter space-y-6">
                <div>
                  <h2 className="text-xl font-extrabold">My Passes &amp; Holds — {activeBuyer.name}</h2>
                  <p className="text-xs text-[var(--text-secondary)]">
                    Seats held for 5 minutes while you finish checkout and your confirmed digital entry passes.
                  </p>
                </div>

                <div className="space-y-3">
                  <h3 className="text-xs font-bold tracking-wider uppercase text-[var(--text-secondary)]">
                    Active Seat Holds ({pendingHolds.length})
                  </h3>
                  {pendingHolds.length === 0 ? (
                    <div className="rounded-2xl p-6 text-center text-xs text-[var(--text-muted)] bg-[var(--bg-surface)] border border-[var(--border-subtle)]">
                      No active holds right now. Open any event in Discover to choose your seats.
                    </div>
                  ) : (
                    <div className="grid grid-cols-1 sm:grid-cols-2 gap-3.5 sm:gap-4">
                      {pendingHolds.map((res) => (
                        <HoldCard
                          key={res.reservationId}
                          res={res}
                          onCheckout={(id) => checkoutMutation.mutate(id)}
                          loading={checkoutMutation.isPending}
                        />
                      ))}
                    </div>
                  )}
                </div>

                <div className="space-y-3.5">
                  <div className="flex items-center justify-between gap-2">
                    <h3 className="flex items-center gap-1.5 text-xs font-bold tracking-wider uppercase text-[var(--text-secondary)]">
                      <ShieldCheck size={15} className="text-[var(--success)]" /> Confirmed Digital Passes ({orders.length})
                    </h3>
                    {totalPassPages > 1 && (
                      <span className="text-[11px] font-mono text-[var(--text-muted)]">
                        Page {safePassesPage}/{totalPassPages}
                      </span>
                    )}
                  </div>
                  {orders.length === 0 ? (
                    <div className="rounded-2xl p-6 text-center text-xs text-[var(--text-muted)] bg-[var(--bg-surface)] border border-[var(--border-subtle)]">
                      No confirmed passes yet for {activeBuyer.name}.
                    </div>
                  ) : (
                    <>
                      <div key={`passes-${safePassesPage}`} className="animate-page-enter grid grid-cols-1 sm:grid-cols-2 gap-3.5 sm:gap-4">
                        {paginatedOrders.map((ord) => {
                          const matchedEv = catalog.find((e) => e.eventId === ord.event_id);
                          return (
                            <div
                              key={ord.id}
                              role="button"
                              tabIndex={0}
                              onClick={() => setSelectedPass(ord)}
                              onKeyDown={(e) => {
                                if (e.key === 'Enter' || e.key === ' ') {
                                  e.preventDefault();
                                  setSelectedPass(ord);
                                }
                              }}
                              className="ticket-perforated rounded-2xl bg-[var(--bg-surface)] border border-[var(--border-subtle)] hover:border-[var(--border-strong)] hover:-translate-y-0.5 active:scale-[0.98] transition-all border-l-4 border-l-rose-500 p-4 flex items-center justify-between gap-3.5 shadow-sm cursor-pointer group text-left"
                            >
                              <div className="space-y-2 min-w-0 flex-1">
                                <div className="flex items-center gap-2 flex-wrap">
                                  <span className="px-2 py-0.5 rounded-full text-[10px] font-bold bg-[var(--info-soft)] text-[var(--info)]">
                                    CONFIRMED
                                  </span>
                                  <span className="px-2 py-0.5 rounded-md bg-[var(--bg-elevated)] text-[10.5px] font-bold">
                                    {ord.ticket_type}
                                  </span>
                                  <span className="ml-auto text-xs font-extrabold">{formatINR(ord.amount)}</span>
                                </div>

                                <div>
                                  <div className="font-extrabold text-sm leading-snug truncate">{ord.event_title}</div>
                                  <div className="text-xs text-[var(--text-secondary)] truncate mt-0.5">
                                    {ord.venue} · {ord.city}
                                    {ord.showtime_label ? ` · ${ord.showtime_label}` : ''}
                                  </div>
                                </div>

                                <div className="flex items-center justify-between gap-2 pt-1">
                                  <span className="px-2.5 py-0.5 rounded-md bg-[var(--accent-soft)] text-[var(--accent-bright)] font-mono text-xs font-bold truncate">
                                    Seats: {ord.seat_labels || `${ord.quantity}x`}
                                  </span>
                                  <span className="inline-flex items-center gap-1 text-[11px] font-bold text-[var(--accent-bright)] group-hover:translate-x-0.5 transition shrink-0">
                                    View Pass <ChevronRight size={13} />
                                  </span>
                                </div>
                              </div>

                              <div className="pl-3 border-l border-dashed border-[var(--border-strong)] shrink-0 flex flex-col items-center gap-1">
                                {matchedEv?.imageUrl ? (
                                  <img
                                    src={matchedEv.imageUrl}
                                    alt=""
                                    className="w-12 h-7 rounded-md object-cover border border-[var(--border-subtle)]"
                                  />
                                ) : null}
                                <div className="p-[1.5px] rounded-lg bg-gradient-to-br from-rose-500 to-amber-400">
                                  <QrStub seed={ord.id} size={48} />
                                </div>
                                <span className="font-mono text-[9px] text-[var(--text-muted)]">TAP QR</span>
                              </div>
                            </div>
                          );
                        })}
                      </div>

                      {totalPassPages > 1 && (
                        <div className="flex items-center justify-between gap-2 pt-2 border-t border-[var(--border-subtle)]">
                          <span className="text-[11px] text-[var(--text-muted)]">
                            Showing {(safePassesPage - 1) * passPageSize + 1}–{Math.min(safePassesPage * passPageSize, orders.length)} of {orders.length} passes
                          </span>
                          <div className="flex items-center gap-1.5">
                            <button
                              type="button"
                              disabled={safePassesPage <= 1}
                              onClick={() => setPassesPage((p) => Math.max(1, p - 1))}
                              className="inline-flex items-center gap-1 px-2.5 py-1.5 rounded-xl text-xs font-semibold bg-[var(--bg-surface)] border border-[var(--border-subtle)] disabled:opacity-40 hover:border-[var(--accent)] active:scale-95 transition cursor-pointer"
                            >
                              <ChevronLeft size={14} /> Prev
                            </button>
                            {Array.from({ length: totalPassPages }, (_, i) => i + 1).map((pNum) => (
                              <button
                                key={pNum}
                                type="button"
                                onClick={() => setPassesPage(pNum)}
                                className={`w-8 h-8 rounded-xl text-xs font-bold border active:scale-95 transition cursor-pointer ${
                                  pNum === safePassesPage
                                    ? 'bg-[var(--accent)] text-white border-[var(--accent)] shadow-sm'
                                    : 'bg-[var(--bg-surface)] text-[var(--text-secondary)] border-[var(--border-subtle)] hover:border-[var(--border-strong)]'
                                }`}
                              >
                                {pNum}
                              </button>
                            ))}
                            <button
                              type="button"
                              disabled={safePassesPage >= totalPassPages}
                              onClick={() => setPassesPage((p) => Math.min(totalPassPages, p + 1))}
                              className="inline-flex items-center gap-1 px-2.5 py-1.5 rounded-xl text-xs font-semibold bg-[var(--bg-surface)] border border-[var(--border-subtle)] disabled:opacity-40 hover:border-[var(--accent)] active:scale-95 transition cursor-pointer"
                            >
                              Next <ChevronRight size={14} />
                            </button>
                          </div>
                        </div>
                      )}
                    </>
                  )}
                </div>
              </div>
            )}

            {activeTab === 'telemetry' && (
              <div className="animate-page-enter space-y-4">
                <div className="flex items-center gap-2">
                  <button
                    type="button"
                    onClick={() => setTelemetrySubTab('live')}
                    className={`inline-flex items-center gap-1.5 px-3.5 py-1.5 rounded-xl text-xs font-bold border active:scale-95 transition cursor-pointer ${
                      telemetrySubTab === 'live'
                        ? 'bg-[var(--accent-soft)] text-[var(--accent-bright)] border-rose-500/35'
                        : 'bg-[var(--bg-surface)] text-[var(--text-secondary)] border-[var(--border-subtle)]'
                    }`}
                  >
                    <Radio size={13} /> Live Metrics
                  </button>
                  <button
                    type="button"
                    onClick={() => setTelemetrySubTab('architecture')}
                    className={`inline-flex items-center gap-1.5 px-3.5 py-1.5 rounded-xl text-xs font-bold border active:scale-95 transition cursor-pointer ${
                      telemetrySubTab === 'architecture'
                        ? 'bg-[var(--accent-soft)] text-[var(--accent-bright)] border-rose-500/35'
                        : 'bg-[var(--bg-surface)] text-[var(--text-secondary)] border-[var(--border-subtle)]'
                    }`}
                  >
                    <Database size={13} /> Architecture
                  </button>
                </div>

                {telemetrySubTab === 'live' ? (
                  <TelemetryView apiBase={API_BASE} showToast={showToast} isAdmin={isAdmin} />
                ) : (
                  <ArchitectureOverview isAdmin={isAdmin} />
                )}
              </div>
            )}

            {activeTab === 'admin' && isAdmin && (
              <Suspense
                fallback={
                  <div className="h-48 rounded-2xl bg-[var(--bg-surface)] border border-[var(--border-subtle)] animate-pulse" />
                }
              >
                <div className="animate-page-enter">
                  <AdminView
                    apiBase={API_BASE}
                    catalog={catalog}
                    onRefresh={invalidateAll}
                    showToast={showToast}
                    onUnauthorized={() => handleLogoutAdmin()}
                  />
                </div>
              </Suspense>
            )}
          </>
        )}
      </main>

      <FloatingTelemetry
        apiBase={API_BASE}
        apiOnline={apiOnline}
        isAdmin={isAdmin}
        showToast={showToast}
      />

      <MobileBottomNav
        activeNavId={mobileNavSection}
        setActiveTab={setActiveTab}
        setMobileNavSection={setMobileNavSection}
        passesCount={pendingHolds.length + orders.length}
        isAdmin={isAdmin}
        onSearchJump={handleSearchJump}
        onDiscoverJump={handleDiscoverJump}
      />

      <AdminLoginModal
        apiBase={API_BASE}
        open={adminLoginOpen}
        onClose={() => setAdminLoginOpen(false)}
      />

      {selectedPass && (
        <PassDetailModal
          order={selectedPass}
          matchedEvent={catalog.find((e) => e.eventId === selectedPass.event_id)}
          buyerName={activeBuyer.name}
          onClose={() => setSelectedPass(null)}
          showToast={showToast}
        />
      )}

      {seatModalEventId && apiOnline && (
        <SeatMapModal
          apiBase={API_BASE}
          eventId={seatModalEventId}
          selectedUser={selectedUser}
          onClose={() => setSeatModalEventId(null)}
          onBooked={(nextTab) => {
            invalidateAll();
            if (nextTab) setActiveTab(nextTab);
          }}
          showToast={showToast}
        />
      )}
    </div>
  );
}
