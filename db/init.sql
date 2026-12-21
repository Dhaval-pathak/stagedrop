-- db/init.sql
-- PostgreSQL schema for StageDrop Flash-Sale Ticketing System
-- Supports 10 original events, poster assets, multi-showtime inventory, interactive District seat maps, and transactional outbox.

CREATE TABLE IF NOT EXISTS users (
  id VARCHAR(64) PRIMARY KEY,
  email VARCHAR(255) UNIQUE NOT NULL,
  name VARCHAR(255) NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  is_blocked BOOLEAN NOT NULL DEFAULT FALSE
);

CREATE TABLE IF NOT EXISTS events (
  id VARCHAR(64) PRIMARY KEY,
  slug VARCHAR(255) UNIQUE NOT NULL,
  title VARCHAR(255) NOT NULL,
  description TEXT,
  category VARCHAR(64) NOT NULL DEFAULT 'Music',
  city VARCHAR(128) NOT NULL DEFAULT 'Bengaluru',
  venue VARCHAR(255),
  poster_gradient VARCHAR(255) NOT NULL DEFAULT 'linear-gradient(135deg,#0ea5e9,#6366f1)',
  image_url TEXT NOT NULL DEFAULT '',
  badge_label VARCHAR(64) NOT NULL DEFAULT 'Featured',
  seat_layout VARCHAR(32) NOT NULL DEFAULT 'THEATER',
  starts_at TIMESTAMPTZ NOT NULL,
  ends_at TIMESTAMPTZ NOT NULL,
  sale_starts_at TIMESTAMPTZ NOT NULL,
  sale_ends_at TIMESTAMPTZ NOT NULL,
  status VARCHAR(32) NOT NULL DEFAULT 'ACTIVE',
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS event_showtimes (
  id VARCHAR(64) PRIMARY KEY,
  event_id VARCHAR(64) NOT NULL REFERENCES events(id) ON DELETE CASCADE,
  slot_label VARCHAR(64) NOT NULL,
  format_label VARCHAR(32) NOT NULL DEFAULT 'LIVE',
  starts_at TIMESTAMPTZ NOT NULL,
  sort_order INT NOT NULL DEFAULT 0,
  UNIQUE (event_id, slot_label)
);

CREATE TABLE IF NOT EXISTS ticket_inventory (
  id VARCHAR(64) PRIMARY KEY,
  event_id VARCHAR(64) NOT NULL REFERENCES events(id) ON DELETE CASCADE,
  showtime_id VARCHAR(64) NOT NULL DEFAULT '',
  ticket_type VARCHAR(64) NOT NULL,
  total_capacity INT NOT NULL,
  remaining_capacity INT NOT NULL,
  price NUMERIC(10,2) NOT NULL,
  base_price NUMERIC(10,2) NOT NULL DEFAULT 0,
  min_price NUMERIC(10,2) NOT NULL DEFAULT 0,
  max_price NUMERIC(10,2) NOT NULL DEFAULT 0,
  surge_enabled BOOLEAN NOT NULL DEFAULT TRUE,
  version INT NOT NULL DEFAULT 0,
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  UNIQUE (event_id, showtime_id, ticket_type)
);

CREATE TABLE IF NOT EXISTS reservations (
  id VARCHAR(64) PRIMARY KEY,
  user_id VARCHAR(64) NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  event_id VARCHAR(64) NOT NULL REFERENCES events(id) ON DELETE CASCADE,
  showtime_id VARCHAR(64) NOT NULL DEFAULT '',
  ticket_type VARCHAR(64) NOT NULL,
  quantity INT NOT NULL CHECK (quantity > 0),
  seat_labels TEXT NOT NULL DEFAULT '',
  unit_price NUMERIC(10,2) NOT NULL DEFAULT 0,
  status VARCHAR(32) NOT NULL DEFAULT 'PENDING',
  expires_at TIMESTAMPTZ NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  paid_at TIMESTAMPTZ,
  payment_reference VARCHAR(255),
  idempotency_key VARCHAR(255) UNIQUE
);

CREATE TABLE IF NOT EXISTS event_seats (
  id VARCHAR(128) PRIMARY KEY,
  event_id VARCHAR(64) NOT NULL REFERENCES events(id) ON DELETE CASCADE,
  showtime_id VARCHAR(64) NOT NULL DEFAULT '',
  ticket_type VARCHAR(64) NOT NULL,
  row_label VARCHAR(8) NOT NULL,
  seat_number INT NOT NULL,
  label VARCHAR(16) NOT NULL,
  status VARCHAR(32) NOT NULL DEFAULT 'AVAILABLE',
  is_best_seat BOOLEAN NOT NULL DEFAULT FALSE,
  seat_kind VARCHAR(24) NOT NULL DEFAULT 'STANDARD',
  reservation_id VARCHAR(64),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  UNIQUE (event_id, showtime_id, label)
);

CREATE TABLE IF NOT EXISTS orders (
  id VARCHAR(64) PRIMARY KEY,
  reservation_id VARCHAR(64) NOT NULL UNIQUE REFERENCES reservations(id) ON DELETE CASCADE,
  user_id VARCHAR(64) NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  event_id VARCHAR(64) NOT NULL REFERENCES events(id) ON DELETE CASCADE,
  showtime_id VARCHAR(64) NOT NULL DEFAULT '',
  ticket_type VARCHAR(64) NOT NULL,
  quantity INT NOT NULL,
  seat_labels TEXT NOT NULL DEFAULT '',
  amount NUMERIC(10,2) NOT NULL,
  status VARCHAR(32) NOT NULL DEFAULT 'PAID',
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS outbox_events (
  id VARCHAR(64) PRIMARY KEY,
  aggregate_type VARCHAR(128) NOT NULL,
  aggregate_id VARCHAR(64) NOT NULL,
  event_type VARCHAR(128) NOT NULL,
  payload JSONB NOT NULL,
  status VARCHAR(32) NOT NULL DEFAULT 'PENDING',
  attempts INT NOT NULL DEFAULT 0,
  max_attempts INT NOT NULL DEFAULT 5,
  next_retry_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  last_error TEXT,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  published_at TIMESTAMPTZ
);

CREATE TABLE IF NOT EXISTS ops_telemetry_state (
  id VARCHAR(32) PRIMARY KEY,
  state JSONB NOT NULL,
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_showtimes_event_sort ON event_showtimes (event_id, sort_order);
CREATE INDEX IF NOT EXISTS idx_reservations_status_expires ON reservations (status, expires_at);
CREATE INDEX IF NOT EXISTS idx_seats_event_status ON event_seats (event_id, showtime_id, status);
CREATE INDEX IF NOT EXISTS idx_seats_reservation ON event_seats (reservation_id);
CREATE INDEX IF NOT EXISTS idx_outbox_events_published ON outbox_events (published_at);
CREATE INDEX IF NOT EXISTS idx_outbox_relay ON outbox_events (status, next_retry_at);

CREATE OR REPLACE VIEW event_inventory_view AS
SELECT e.id AS event_id, e.title, e.category, e.city, e.venue, e.poster_gradient, e.image_url, e.badge_label, e.seat_layout,
       COALESCE(es.id, '') AS showtime_id,
       COALESCE(es.slot_label, '') AS slot_label,
       COALESCE(es.format_label, 'LIVE') AS format_label,
       COALESCE(es.starts_at, e.starts_at) AS starts_at,
       ti.ticket_type, ti.total_capacity, ti.remaining_capacity, ti.price, ti.base_price, ti.min_price, ti.max_price, ti.surge_enabled
FROM events e
JOIN ticket_inventory ti ON ti.event_id = e.id
LEFT JOIN event_showtimes es ON es.id = ti.showtime_id
ORDER BY COALESCE(es.starts_at, e.starts_at) ASC, e.id ASC, ti.price DESC;
