package store

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Store wraps a PostgreSQL connection pool for transactional ticketing and outbox operations.
type Store struct {
	pool *pgxpool.Pool
}

// PoolOptions configures PostgreSQL connection pool sizing.
type PoolOptions struct {
	MaxConns int32
	MinConns int32
}

// New creates a Store backed by a configured pgxpool.Pool with default sizing.
func New(ctx context.Context, databaseURL string) (*Store, error) {
	return NewWithOptions(ctx, databaseURL, PoolOptions{})
}

// NewWithOptions creates a Store backed by a pgxpool.Pool tuned for local or constrained cloud DB plans.
func NewWithOptions(ctx context.Context, databaseURL string, opts PoolOptions) (*Store, error) {
	cfg, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		return nil, fmt.Errorf("parse database url: %w", err)
	}
	maxConns := opts.MaxConns
	if maxConns <= 0 {
		maxConns = 40
	}
	minConns := opts.MinConns
	if minConns <= 0 {
		minConns = 4
	}
	if minConns > maxConns {
		minConns = maxConns
	}
	cfg.MaxConns = maxConns
	cfg.MinConns = minConns
	cfg.MaxConnLifetime = 30 * time.Minute
	cfg.MaxConnIdleTime = 5 * time.Minute

	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("connect pgx pool: %w", err)
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping postgres: %w", err)
	}

	return &Store{pool: pool}, nil
}

// Close releases all pooled database connections.
func (s *Store) Close() {
	if s.pool != nil {
		s.pool.Close()
	}
}

// Ping verifies database connectivity for /health checks.
func (s *Store) Ping(ctx context.Context) error {
	return s.pool.Ping(ctx)
}

// PoolStat exposes pgxpool utilization metrics for the Telemetry dashboard.
func (s *Store) PoolStat() *pgxpool.Stat {
	if s.pool == nil {
		return nil
	}
	return s.pool.Stat()
}

// EnsureSchemaAndSeed guarantees required tables, 50 curated events, showtimes, dual-layout seat grids, and view exist.
func (s *Store) EnsureSchemaAndSeed(ctx context.Context) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin schema sync: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	// Serialize DDL across concurrent API and worker startups to prevent pg_type race errors.
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(74829103)`); err != nil {
		return fmt.Errorf("acquire schema advisory lock: %w", err)
	}

	ddl := `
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
  poster_gradient VARCHAR(255) NOT NULL DEFAULT 'linear-gradient(135deg,#f43f5e,#f59e0b)',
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

ALTER TABLE events ADD COLUMN IF NOT EXISTS category VARCHAR(64) NOT NULL DEFAULT 'Music';
ALTER TABLE events ADD COLUMN IF NOT EXISTS city VARCHAR(128) NOT NULL DEFAULT 'Bengaluru';
ALTER TABLE events ADD COLUMN IF NOT EXISTS poster_gradient VARCHAR(255) NOT NULL DEFAULT 'linear-gradient(135deg,#f43f5e,#f59e0b)';
ALTER TABLE events ADD COLUMN IF NOT EXISTS image_url TEXT NOT NULL DEFAULT '';
ALTER TABLE events ADD COLUMN IF NOT EXISTS badge_label VARCHAR(64) NOT NULL DEFAULT 'Featured';
ALTER TABLE events ADD COLUMN IF NOT EXISTS seat_layout VARCHAR(32) NOT NULL DEFAULT 'THEATER';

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
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

ALTER TABLE ticket_inventory ADD COLUMN IF NOT EXISTS showtime_id VARCHAR(64) NOT NULL DEFAULT '';
ALTER TABLE ticket_inventory ADD COLUMN IF NOT EXISTS base_price NUMERIC(10,2) NOT NULL DEFAULT 0;
ALTER TABLE ticket_inventory ADD COLUMN IF NOT EXISTS min_price NUMERIC(10,2) NOT NULL DEFAULT 0;
ALTER TABLE ticket_inventory ADD COLUMN IF NOT EXISTS max_price NUMERIC(10,2) NOT NULL DEFAULT 0;
ALTER TABLE ticket_inventory ADD COLUMN IF NOT EXISTS surge_enabled BOOLEAN NOT NULL DEFAULT TRUE;
ALTER TABLE ticket_inventory DROP CONSTRAINT IF EXISTS ticket_inventory_event_id_ticket_type_key;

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

ALTER TABLE reservations ADD COLUMN IF NOT EXISTS showtime_id VARCHAR(64) NOT NULL DEFAULT '';
ALTER TABLE reservations ADD COLUMN IF NOT EXISTS seat_labels TEXT NOT NULL DEFAULT '';
ALTER TABLE reservations ADD COLUMN IF NOT EXISTS unit_price NUMERIC(10,2) NOT NULL DEFAULT 0;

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
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

ALTER TABLE event_seats ALTER COLUMN id TYPE VARCHAR(128);
ALTER TABLE event_seats ADD COLUMN IF NOT EXISTS showtime_id VARCHAR(64) NOT NULL DEFAULT '';
ALTER TABLE event_seats ADD COLUMN IF NOT EXISTS is_best_seat BOOLEAN NOT NULL DEFAULT FALSE;
ALTER TABLE event_seats ADD COLUMN IF NOT EXISTS seat_kind VARCHAR(24) NOT NULL DEFAULT 'STANDARD';
ALTER TABLE event_seats DROP CONSTRAINT IF EXISTS event_seats_event_id_label_key;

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

ALTER TABLE orders ADD COLUMN IF NOT EXISTS showtime_id VARCHAR(64) NOT NULL DEFAULT '';
ALTER TABLE orders ADD COLUMN IF NOT EXISTS seat_labels TEXT NOT NULL DEFAULT '';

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

ALTER TABLE outbox_events ADD COLUMN IF NOT EXISTS status VARCHAR(32) NOT NULL DEFAULT 'PENDING';
ALTER TABLE outbox_events ADD COLUMN IF NOT EXISTS attempts INT NOT NULL DEFAULT 0;
ALTER TABLE outbox_events ADD COLUMN IF NOT EXISTS max_attempts INT NOT NULL DEFAULT 5;
ALTER TABLE outbox_events ADD COLUMN IF NOT EXISTS next_retry_at TIMESTAMPTZ NOT NULL DEFAULT NOW();
ALTER TABLE outbox_events ADD COLUMN IF NOT EXISTS last_error TEXT;

-- Clean up legacy placeholder events and pre-showtime un-scoped rows before creating showtime unique indexes.
DELETE FROM events WHERE id LIKE 'evt_demo%' OR slug LIKE 'demo%' OR LOWER(title) LIKE '%demo%' OR LOWER(city) = 'mumbai';
DELETE FROM event_seats WHERE showtime_id = '';
DELETE FROM ticket_inventory WHERE showtime_id = '';

CREATE UNIQUE INDEX IF NOT EXISTS uq_ticket_inventory_event_showtime_tier ON ticket_inventory (event_id, showtime_id, ticket_type);
CREATE UNIQUE INDEX IF NOT EXISTS uq_event_seats_event_showtime_label ON event_seats (event_id, showtime_id, label);
CREATE INDEX IF NOT EXISTS idx_showtimes_event_sort ON event_showtimes (event_id, sort_order);
CREATE INDEX IF NOT EXISTS idx_reservations_status_expires ON reservations (status, expires_at);
CREATE INDEX IF NOT EXISTS idx_seats_event_status ON event_seats (event_id, showtime_id, status);
CREATE INDEX IF NOT EXISTS idx_seats_reservation ON event_seats (reservation_id);
CREATE INDEX IF NOT EXISTS idx_outbox_events_published ON outbox_events (published_at);
CREATE INDEX IF NOT EXISTS idx_outbox_relay ON outbox_events (status, next_retry_at);

DROP VIEW IF EXISTS event_inventory_view;
CREATE VIEW event_inventory_view AS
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
`
	if _, err := tx.Exec(ctx, ddl); err != nil {
		return fmt.Errorf("ensure schema: %w", err)
	}

	usersSQL := `
INSERT INTO users (id, email, name, is_blocked)
VALUES
  ('usr_alice', 'aarav.mehta@stagedrop.in', 'Aarav Mehta', FALSE),
  ('usr_bob', 'rohan.kapoor@stagedrop.in', 'Rohan Kapoor', FALSE),
  ('usr_charlie', 'meera.nair@stagedrop.in', 'Meera Nair', FALSE)
ON CONFLICT (id) DO UPDATE SET name = EXCLUDED.name, email = EXCLUDED.email;
`
	if _, err := tx.Exec(ctx, usersSQL); err != nil {
		return fmt.Errorf("seed users: %w", err)
	}

	catalog := buildSeedCatalog()

	// Inspect existing seat counts & layout signatures per showtime so steady-state restarts skip redundant seat UPSERTs (< 200ms).
	existingSeats := make(map[string]struct {
		count  int
		hasPit bool
	})
	stStatRows, err := tx.Query(ctx, `
		SELECT showtime_id, COUNT(*), COALESCE(BOOL_OR(row_label = 'PIT'), FALSE)
		FROM event_seats
		GROUP BY showtime_id
	`)
	if err != nil {
		return fmt.Errorf("inspect existing seat grids: %w", err)
	}
	for stStatRows.Next() {
		var stID string
		var cnt int
		var hasPit bool
		if err := stStatRows.Scan(&stID, &cnt, &hasPit); err != nil {
			stStatRows.Close()
			return fmt.Errorf("scan existing seat stats: %w", err)
		}
		existingSeats[stID] = struct {
			count  int
			hasPit bool
		}{count: cnt, hasPit: hasPit}
	}
	stStatRows.Close()

	nowDay := time.Now().Truncate(24 * time.Hour)
	seatBatch := &pgx.Batch{}

	for _, ev := range catalog {
		evDay := nowDay.Add(time.Duration(ev.daysOut) * 24 * time.Hour)
		firstShow := ev.showtimes[0]
		firstStartsAt := time.Date(evDay.Year(), evDay.Month(), evDay.Day(), firstShow.hour, firstShow.min, 0, 0, time.Local)

		_, err := tx.Exec(ctx, `
			INSERT INTO events (id, slug, title, description, category, city, venue, poster_gradient, image_url, badge_label, seat_layout, starts_at, ends_at, sale_starts_at, sale_ends_at, status)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11,
			        $12::timestamptz,
			        $12::timestamptz + INTERVAL '3 hours',
			        NOW() - INTERVAL '1 hour',
			        NOW() + INTERVAL '45 days',
			        'ACTIVE')
			ON CONFLICT (id) DO UPDATE SET
				slug = EXCLUDED.slug,
				title = EXCLUDED.title,
				description = EXCLUDED.description,
				category = EXCLUDED.category,
				city = EXCLUDED.city,
				venue = EXCLUDED.venue,
				poster_gradient = EXCLUDED.poster_gradient,
				image_url = EXCLUDED.image_url,
				badge_label = EXCLUDED.badge_label,
				seat_layout = EXCLUDED.seat_layout,
				starts_at = EXCLUDED.starts_at,
				ends_at = EXCLUDED.ends_at,
				sale_starts_at = EXCLUDED.sale_starts_at,
				sale_ends_at = EXCLUDED.sale_ends_at,
				status = 'ACTIVE'
		`, ev.id, ev.slug, ev.title, ev.desc, ev.category, ev.city, ev.venue, ev.gradient, ev.imageURL, ev.badge, ev.seatLayout, firstStartsAt)
		if err != nil {
			return fmt.Errorf("seed event %s: %w", ev.id, err)
		}

		expectedSeatsPerShow := 0
		for _, t := range ev.tiers {
			for _, r := range t.rows {
				expectedSeatsPerShow += r.count
			}
		}

		for stIdx, st := range ev.showtimes {
			showtimeID := fmt.Sprintf("%s_%s", ev.id, st.suffix)
			startsAt := time.Date(evDay.Year(), evDay.Month(), evDay.Day(), st.hour, st.min, 0, 0, time.Local)

			_, err := tx.Exec(ctx, `
				INSERT INTO event_showtimes (id, event_id, slot_label, format_label, starts_at, sort_order)
				VALUES ($1, $2, $3, $4, $5, $6)
				ON CONFLICT (id) DO UPDATE SET
					slot_label = EXCLUDED.slot_label,
					format_label = EXCLUDED.format_label,
					starts_at = EXCLUDED.starts_at,
					sort_order = EXCLUDED.sort_order
			`, showtimeID, ev.id, st.slot, st.format, startsAt, stIdx+1)
			if err != nil {
				return fmt.Errorf("seed showtime %s: %w", showtimeID, err)
			}

			stat, hasExisting := existingSeats[showtimeID]
			needsStadiumFlag := ev.seatLayout == "STADIUM_CENTER"
			seatsAlreadyValid := hasExisting && stat.count == expectedSeatsPerShow && stat.hasPit == needsStadiumFlag

			// If showtime switched layout (e.g. THEATER -> STADIUM_CENTER), replace its seat rows cleanly.
			if hasExisting && !seatsAlreadyValid {
				if _, err := tx.Exec(ctx, `DELETE FROM event_seats WHERE showtime_id = $1`, showtimeID); err != nil {
					return fmt.Errorf("reset seats for upgraded layout %s: %w", showtimeID, err)
				}
			}

			for _, t := range ev.tiers {
				capCount := 0
				for _, r := range t.rows {
					capCount += r.count
				}
				invID := fmt.Sprintf("inv_%s_%s", showtimeID, t.suffix)
				_, err := tx.Exec(ctx, `
					INSERT INTO ticket_inventory (id, event_id, showtime_id, ticket_type, total_capacity, remaining_capacity, price, base_price, min_price, max_price, surge_enabled, version)
					VALUES ($1, $2, $3, $4, $5, $5, $6::numeric(10,2), $6::numeric(10,2), $6::numeric(10,2), $7::numeric(10,2), TRUE, 0)
					ON CONFLICT (event_id, showtime_id, ticket_type) DO UPDATE SET
						total_capacity = EXCLUDED.total_capacity,
						remaining_capacity = GREATEST(0, EXCLUDED.total_capacity - (
							SELECT COUNT(*) FROM event_seats es
							WHERE es.showtime_id = EXCLUDED.showtime_id
							  AND es.ticket_type = EXCLUDED.ticket_type
							  AND es.status IN ('HELD', 'SOLD')
						)),
						base_price = CASE WHEN ticket_inventory.base_price = 0 THEN EXCLUDED.base_price ELSE ticket_inventory.base_price END,
						min_price  = CASE WHEN ticket_inventory.min_price  = 0 THEN EXCLUDED.min_price  ELSE ticket_inventory.min_price  END,
						max_price  = CASE WHEN ticket_inventory.max_price  = 0 THEN EXCLUDED.max_price  ELSE ticket_inventory.max_price  END
				`, invID, ev.id, showtimeID, t.tier, capCount, t.basePrice, t.maxPrice)
				if err != nil {
					return fmt.Errorf("seed inventory %s/%s: %w", showtimeID, t.tier, err)
				}

				if seatsAlreadyValid {
					continue
				}

				for _, rowSpec := range t.rows {
					for num := 1; num <= rowSpec.count; num++ {
						label := fmt.Sprintf("%s%d", rowSpec.label, num)
						seatID := fmt.Sprintf("%s_%s", showtimeID, label)
						isBest := rowSpec.bestMax > 0 && num >= rowSpec.bestMin && num <= rowSpec.bestMax
						seatKind := "STANDARD"
						if rowSpec.accessMax > 0 && num >= rowSpec.accessMin && num <= rowSpec.accessMax {
							seatKind = "ACCESSIBLE"
							isBest = false
						}
						seatBatch.Queue(`
							INSERT INTO event_seats (id, event_id, showtime_id, ticket_type, row_label, seat_number, label, status, is_best_seat, seat_kind)
							VALUES ($1, $2, $3, $4, $5, $6, $7, 'AVAILABLE', $8, $9)
							ON CONFLICT (event_id, showtime_id, label) DO UPDATE SET
								is_best_seat = EXCLUDED.is_best_seat,
								seat_kind = EXCLUDED.seat_kind
						`, seatID, ev.id, showtimeID, t.tier, rowSpec.label, num, label, isBest, seatKind)
					}
				}
			}
		}
	}

	if seatBatch.Len() > 0 {
		br := tx.SendBatch(ctx, seatBatch)
		for i := 0; i < seatBatch.Len(); i++ {
			if _, err := br.Exec(); err != nil {
				_ = br.Close()
				return fmt.Errorf("seed seat batch item %d: %w", i, err)
			}
		}
		if err := br.Close(); err != nil {
			return fmt.Errorf("close seat batch: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit schema sync: %w", err)
	}

	return nil
}

func generateID(prefix string) string {
	b := make([]byte, 4)
	if _, err := rand.Read(b); err != nil {
		return fmt.Sprintf("%s_%d", prefix, time.Now().UnixNano())
	}
	return prefix + "_" + hex.EncodeToString(b)
}
