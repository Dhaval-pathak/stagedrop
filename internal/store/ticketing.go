package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/Dhaval-pathak/flash-sale-ticketing-system/internal/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// TicketingRepository defines transactional ticketing operations consumed by HTTP handlers.
type TicketingRepository interface {
	Ping(ctx context.Context) error
	PoolStat() *pgxpool.Stat
	ListUsers(ctx context.Context) ([]domain.User, error)
	ListEvents(ctx context.Context) ([]domain.EventTier, error)
	ListEventSummaries(ctx context.Context) ([]domain.EventSummary, error)
	GetEvent(ctx context.Context, eventID string) ([]domain.EventTier, error)
	GetEventSeats(ctx context.Context, eventID, showtimeID string) (*domain.EventSeatsResponse, error)
	ListReservations(ctx context.Context, userID string) ([]domain.ReservationItem, error)
	GetReservation(ctx context.Context, id string) (*domain.ReservationDetail, error)
	Reserve(ctx context.Context, req domain.ReserveRequest) (*domain.ReserveResponse, error)
	Checkout(ctx context.Context, reservationID string, req domain.CheckoutRequest) (*domain.CheckoutResponse, error)
	ListOrders(ctx context.Context, userID string) ([]domain.OrderItem, error)
	GetOrder(ctx context.Context, id string) (*domain.OrderItem, error)
	ExpirePendingReservations(ctx context.Context) (*domain.ExpireResult, error)
	AdminReset(ctx context.Context) error
	UpdatePricing(ctx context.Context, req domain.PricingUpdateRequest) (*domain.EventTier, error)
	ListOutbox(ctx context.Context, limit int) ([]domain.OutboxEvent, error)
	OutboxCounts(ctx context.Context) (pending, published, deadLetter int, err error)
	LoadTelemetryState(ctx context.Context) ([]byte, error)
	SaveTelemetryState(ctx context.Context, state []byte) error
}

// ComputeDynamicPrice calculates live surge price clamped within [minPrice, maxPrice].
func ComputeDynamicPrice(baseStr, minStr, maxStr string, total, remaining int, surgeEnabled bool) (effective string, surgePct int, reason string) {
	base := parseMoneyCents(baseStr)
	if base <= 0 {
		return "0.00", 0, "Standard Price"
	}
	minC := parseMoneyCents(minStr)
	maxC := parseMoneyCents(maxStr)
	if minC <= 0 {
		minC = base
	}
	if maxC < base {
		maxC = base
	}

	if !surgeEnabled || total <= 0 {
		return formatCents(base), 0, "Fixed Price"
	}

	ratio := float64(remaining) / float64(total)
	mult := 1.0
	reason = "Early Bird"
	switch {
	case ratio < 0.15:
		mult = 1.60
		reason = "Last Few (+60%)"
	case ratio < 0.30:
		mult = 1.35
		reason = "High Demand (+35%)"
	case ratio < 0.60:
		mult = 1.15
		reason = "Filling Fast (+15%)"
	}

	eff := int64(math.Round(float64(base) * mult))
	if eff < minC {
		eff = minC
	}
	if eff > maxC {
		eff = maxC
	}
	pct := int(math.Round((float64(eff-base) / float64(base)) * 100))
	if pct < 0 {
		pct = 0
	}
	return formatCents(eff), pct, reason
}

// ListUsers returns all buyer accounts ordered by creation timestamp.
func (s *Store) ListUsers(ctx context.Context) ([]domain.User, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, email, name, is_blocked, created_at
		FROM users
		ORDER BY created_at ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	users := make([]domain.User, 0)
	for rows.Next() {
		var u domain.User
		if err := rows.Scan(&u.ID, &u.Email, &u.Name, &u.IsBlocked, &u.CreatedAt); err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, rows.Err()
}

// ListEvents returns active showtime inventory tiers enriched with live dynamic surge prices.
func (s *Store) ListEvents(ctx context.Context) ([]domain.EventTier, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT event_id, title, category, city, COALESCE(venue, ''), poster_gradient, COALESCE(image_url, ''), badge_label, COALESCE(seat_layout, 'THEATER'),
		       showtime_id, slot_label, format_label, starts_at,
		       ticket_type, total_capacity, remaining_capacity,
		       CASE WHEN base_price > 0 THEN base_price::text ELSE price::text END,
		       CASE WHEN min_price > 0 THEN min_price::text ELSE price::text END,
		       CASE WHEN max_price > 0 THEN max_price::text ELSE price::text END,
		       surge_enabled
		FROM event_inventory_view
		ORDER BY starts_at ASC, event_id ASC, showtime_id ASC, base_price DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tiers := make([]domain.EventTier, 0)
	for rows.Next() {
		var t domain.EventTier
		if err := rows.Scan(
			&t.EventID, &t.Title, &t.Category, &t.City, &t.Venue, &t.PosterGradient, &t.ImageURL, &t.BadgeLabel, &t.SeatLayout,
			&t.ShowtimeID, &t.SlotLabel, &t.FormatLabel, &t.StartsAt,
			&t.TicketType, &t.TotalCapacity, &t.RemainingCapacity,
			&t.BasePrice, &t.MinPrice, &t.MaxPrice, &t.SurgeEnabled,
		); err != nil {
			return nil, err
		}
		t.Price, t.SurgePct, t.PriceReason = ComputeDynamicPrice(
			t.BasePrice, t.MinPrice, t.MaxPrice, t.TotalCapacity, t.RemainingCapacity, t.SurgeEnabled,
		)
		tiers = append(tiers, t)
	}
	return tiers, rows.Err()
}

// ListEventSummaries groups all events with their primary showtime tiers and aggregated capacity for District-style cards.
func (s *Store) ListEventSummaries(ctx context.Context) ([]domain.EventSummary, error) {
	descRows, err := s.pool.Query(ctx, `SELECT id, COALESCE(description, ''), starts_at FROM events`)
	if err != nil {
		return nil, err
	}
	descs := make(map[string]string)
	eventStarts := make(map[string]time.Time)
	for descRows.Next() {
		var id, desc string
		var starts time.Time
		if err := descRows.Scan(&id, &desc, &starts); err != nil {
			descRows.Close()
			return nil, err
		}
		descs[id] = desc
		eventStarts[id] = starts
	}
	descRows.Close()

	tiers, err := s.ListEvents(ctx)
	if err != nil {
		return nil, err
	}

	order := make([]string, 0)
	grouped := make(map[string]*domain.EventSummary)
	firstShowtime := make(map[string]string)
	seenShowtimes := make(map[string]map[string]bool)

	for _, t := range tiers {
		ev, ok := grouped[t.EventID]
		if !ok {
			starts := t.StartsAt
			if sAt, exists := eventStarts[t.EventID]; exists && !sAt.IsZero() {
				starts = sAt
			}
			ev = &domain.EventSummary{
				EventID:        t.EventID,
				Title:          t.Title,
				Description:    descs[t.EventID],
				Category:       t.Category,
				City:           t.City,
				Venue:          t.Venue,
				PosterGradient: t.PosterGradient,
				ImageURL:       t.ImageURL,
				BadgeLabel:     t.BadgeLabel,
				SeatLayout:     t.SeatLayout,
				StartsAt:       starts,
				LowestPrice:    t.Price,
				Tiers:          make([]domain.EventTier, 0),
			}
			grouped[t.EventID] = ev
			firstShowtime[t.EventID] = t.ShowtimeID
			seenShowtimes[t.EventID] = make(map[string]bool)
			order = append(order, t.EventID)
		}
		if t.ShowtimeID != "" && !seenShowtimes[t.EventID][t.ShowtimeID] {
			seenShowtimes[t.EventID][t.ShowtimeID] = true
			ev.ShowtimesCount++
		}
		if t.ShowtimeID == firstShowtime[t.EventID] {
			ev.Tiers = append(ev.Tiers, t)
		}
		ev.TotalRemaining += t.RemainingCapacity
		ev.TotalCapacity += t.TotalCapacity
		if parseMoneyCents(t.Price) < parseMoneyCents(ev.LowestPrice) {
			ev.LowestPrice = t.Price
		}
	}

	out := make([]domain.EventSummary, 0, len(order))
	for _, id := range order {
		out = append(out, *grouped[id])
	}
	return out, nil
}

// GetEvent returns tiers for the event's primary showtime or ErrNotFound if no rows exist.
func (s *Store) GetEvent(ctx context.Context, eventID string) ([]domain.EventTier, error) {
	all, err := s.ListEvents(ctx)
	if err != nil {
		return nil, err
	}
	tiers := make([]domain.EventTier, 0)
	var firstShowtime string
	for _, t := range all {
		if t.EventID != eventID {
			continue
		}
		if firstShowtime == "" {
			firstShowtime = t.ShowtimeID
		}
		if t.ShowtimeID == firstShowtime {
			tiers = append(tiers, t)
		}
	}
	if len(tiers) == 0 {
		return nil, domain.ErrNotFound
	}
	return tiers, nil
}

// GetEventSeats returns event summary, selectable showtimes, dynamic tier pricing, and the seat grid for the requested showtime.
func (s *Store) GetEventSeats(ctx context.Context, eventID, showtimeID string) (*domain.EventSeatsResponse, error) {
	summaries, err := s.ListEventSummaries(ctx)
	if err != nil {
		return nil, err
	}
	var target *domain.EventSummary
	for i := range summaries {
		if summaries[i].EventID == eventID {
			target = &summaries[i]
			break
		}
	}
	if target == nil {
		return nil, domain.ErrNotFound
	}

	stRows, err := s.pool.Query(ctx, `
		SELECT id, event_id, slot_label, format_label, starts_at, sort_order
		FROM event_showtimes
		WHERE event_id = $1
		ORDER BY sort_order ASC, starts_at ASC
	`, eventID)
	if err != nil {
		return nil, err
	}
	defer stRows.Close()

	showtimes := make([]domain.Showtime, 0)
	for stRows.Next() {
		var st domain.Showtime
		if err := stRows.Scan(&st.ID, &st.EventID, &st.SlotLabel, &st.FormatLabel, &st.StartsAt, &st.SortOrder); err != nil {
			return nil, err
		}
		showtimes = append(showtimes, st)
	}
	if err := stRows.Err(); err != nil {
		return nil, err
	}

	activeShowtime := strings.TrimSpace(showtimeID)
	validShowtime := false
	for _, st := range showtimes {
		if st.ID == activeShowtime {
			validShowtime = true
			break
		}
	}
	if activeShowtime == "" && len(showtimes) > 0 {
		activeShowtime = showtimes[0].ID
		validShowtime = true
	}
	if len(showtimes) > 0 && !validShowtime {
		return nil, fmt.Errorf("%w: showtime not found for this event", domain.ErrNotFound)
	}

	allTiers, err := s.ListEvents(ctx)
	if err != nil {
		return nil, err
	}
	activeTiers := make([]domain.EventTier, 0)
	tierPrice := make(map[string]string)
	for _, t := range allTiers {
		if t.EventID == eventID && (activeShowtime == "" || t.ShowtimeID == activeShowtime) {
			activeTiers = append(activeTiers, t)
			tierPrice[t.TicketType] = t.Price
		}
	}

	rows, err := s.pool.Query(ctx, `
		SELECT id, event_id, COALESCE(showtime_id, ''), ticket_type, row_label, seat_number, label, status,
		       COALESCE(is_best_seat, FALSE), COALESCE(seat_kind, 'STANDARD'), reservation_id
		FROM event_seats
		WHERE event_id = $1 AND ($2::text = '' OR showtime_id = $2::text)
		ORDER BY row_label DESC, seat_number ASC
	`, eventID, activeShowtime)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	seats := make([]domain.Seat, 0)
	for rows.Next() {
		var seat domain.Seat
		if err := rows.Scan(
			&seat.ID, &seat.EventID, &seat.ShowtimeID, &seat.TicketType,
			&seat.RowLabel, &seat.SeatNumber, &seat.Label, &seat.Status,
			&seat.IsBestSeat, &seat.SeatKind, &seat.ReservationID,
		); err != nil {
			return nil, err
		}
		seat.Price = tierPrice[seat.TicketType]
		seats = append(seats, seat)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return &domain.EventSeatsResponse{
		Event:            *target,
		Showtimes:        showtimes,
		ActiveShowtimeID: activeShowtime,
		Tiers:            activeTiers,
		Seats:            seats,
	}, nil
}

// ListReservations returns up to 25 reservations optionally filtered by userID.
func (s *Store) ListReservations(ctx context.Context, userID string) ([]domain.ReservationItem, error) {
	var userFilter *string
	if strings.TrimSpace(userID) != "" {
		userFilter = &userID
	}

	rows, err := s.pool.Query(ctx, `
		SELECT
			r.id,
			r.user_id,
			u.name,
			u.email,
			r.event_id,
			COALESCE(r.showtime_id, ''),
			COALESCE(es.slot_label || ' · ' || es.format_label, ''),
			e.title,
			r.ticket_type,
			r.quantity,
			COALESCE(r.seat_labels, ''),
			CASE WHEN r.unit_price > 0 THEN r.unit_price::text ELSE COALESCE(ti.price::text, '0.00') END,
			CASE WHEN r.unit_price > 0 THEN (r.unit_price * r.quantity)::numeric(10,2)::text ELSE COALESCE((ti.price * r.quantity)::numeric(10,2)::text, '0.00') END,
			r.status,
			r.expires_at,
			r.created_at
		FROM reservations r
		JOIN users u ON u.id = r.user_id
		JOIN events e ON e.id = r.event_id
		LEFT JOIN event_showtimes es ON es.id = r.showtime_id
		LEFT JOIN ticket_inventory ti ON ti.event_id = r.event_id AND ti.showtime_id = r.showtime_id AND ti.ticket_type = r.ticket_type
		WHERE ($1::text IS NULL OR r.user_id = $1)
		ORDER BY
			CASE
				WHEN r.status = 'PENDING' THEN 1
				WHEN r.status = 'PAID' THEN 2
				ELSE 3
			END,
			r.created_at DESC
		LIMIT 25
	`, userFilter)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]domain.ReservationItem, 0)
	for rows.Next() {
		var item domain.ReservationItem
		if err := rows.Scan(
			&item.ReservationID,
			&item.UserID,
			&item.UserName,
			&item.UserEmail,
			&item.EventID,
			&item.ShowtimeID,
			&item.ShowtimeLabel,
			&item.EventTitle,
			&item.TicketType,
			&item.Quantity,
			&item.SeatLabels,
			&item.PricePerTicket,
			&item.TotalPrice,
			&item.Status,
			&item.ExpiresAt,
			&item.CreatedAt,
		); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

// GetReservation looks up a single reservation by ID.
func (s *Store) GetReservation(ctx context.Context, id string) (*domain.ReservationDetail, error) {
	var d domain.ReservationDetail
	err := s.pool.QueryRow(ctx, `
		SELECT
			r.id,
			r.user_id,
			u.name,
			r.event_id,
			COALESCE(r.showtime_id, ''),
			e.title,
			r.ticket_type,
			r.quantity,
			COALESCE(r.seat_labels, ''),
			CASE WHEN r.unit_price > 0 THEN r.unit_price::text ELSE COALESCE(ti.price::text, '0.00') END,
			r.status,
			r.expires_at,
			r.created_at,
			r.paid_at,
			r.payment_reference
		FROM reservations r
		JOIN events e ON e.id = r.event_id
		JOIN users u ON u.id = r.user_id
		LEFT JOIN ticket_inventory ti ON ti.event_id = r.event_id AND ti.showtime_id = r.showtime_id AND ti.ticket_type = r.ticket_type
		WHERE r.id = $1
	`, id).Scan(
		&d.ID,
		&d.UserID,
		&d.UserName,
		&d.EventID,
		&d.ShowtimeID,
		&d.EventTitle,
		&d.TicketType,
		&d.Quantity,
		&d.SeatLabels,
		&d.PricePerTicket,
		&d.Status,
		&d.ExpiresAt,
		&d.CreatedAt,
		&d.PaidAt,
		&d.PaymentReference,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &d, nil
}

// Reserve atomically acquires row locks on ticket_inventory & selected seats, applies dynamic price, inserts a PENDING hold, and writes an outbox event.
func (s *Store) Reserve(ctx context.Context, req domain.ReserveRequest) (*domain.ReserveResponse, error) {
	if req.EventID == "" || req.TicketType == "" {
		return nil, fmt.Errorf("%w: eventId and ticketType are required", domain.ErrBadRequest)
	}
	qty := req.Quantity
	if len(req.SeatIDs) > 0 {
		qty = len(req.SeatIDs)
	}
	if qty == 0 {
		qty = 1
	}
	if qty < 0 {
		return nil, fmt.Errorf("%w: quantity must be greater than 0", domain.ErrBadRequest)
	}
	expirySec := req.ExpiresInSeconds
	if expirySec <= 0 {
		expirySec = 300
	}

	if req.IdempotencyKey != "" {
		if replayed, ok, err := s.lookupReservationByIdempotency(ctx, req.IdempotencyKey); err != nil {
			return nil, err
		} else if ok {
			return replayed, nil
		}
	}

	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	// 1. Resolve & validate buyer
	uid := req.UserID
	var userName string
	if uid != "" {
		var isBlocked bool
		err = tx.QueryRow(ctx, `SELECT id, name, is_blocked FROM users WHERE id = $1`, uid).Scan(&uid, &userName, &isBlocked)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("%w: user not found", domain.ErrNotFound)
		}
		if err != nil {
			return nil, err
		}
		if isBlocked {
			return nil, domain.ErrUserBlocked
		}
	} else {
		err = tx.QueryRow(ctx, `SELECT id, name FROM users ORDER BY created_at ASC LIMIT 1`).Scan(&uid, &userName)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("%w: no user configured", domain.ErrNotFound)
		}
		if err != nil {
			return nil, err
		}
	}

	// 2. Validate event, sale window, and resolve showtime (defaulting to primary showtime if omitted)
	var eventTitle, eventStatus string
	var saleStartsAt, saleEndsAt time.Time
	err = tx.QueryRow(ctx, `
		SELECT title, status, sale_starts_at, sale_ends_at
		FROM events
		WHERE id = $1
	`, req.EventID).Scan(&eventTitle, &eventStatus, &saleStartsAt, &saleEndsAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("%w: event not found", domain.ErrNotFound)
	}
	if err != nil {
		return nil, err
	}
	now := time.Now()
	if saleStartsAt.After(now) {
		return nil, fmt.Errorf("%w: ticket sale has not started yet", domain.ErrSaleNotActive)
	}
	if saleEndsAt.Before(now) {
		return nil, fmt.Errorf("%w: ticket sale has already ended", domain.ErrSaleNotActive)
	}

	showtimeID := strings.TrimSpace(req.ShowtimeID)
	var showtimeLabel string
	if showtimeID == "" {
		err = tx.QueryRow(ctx, `
			SELECT id, slot_label || ' · ' || format_label
			FROM event_showtimes
			WHERE event_id = $1
			ORDER BY sort_order ASC, starts_at ASC
			LIMIT 1
		`, req.EventID).Scan(&showtimeID, &showtimeLabel)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return nil, err
		}
	} else {
		err = tx.QueryRow(ctx, `
			SELECT slot_label || ' · ' || format_label
			FROM event_showtimes
			WHERE id = $1 AND event_id = $2
		`, showtimeID, req.EventID).Scan(&showtimeLabel)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("%w: showtime not found for this event", domain.ErrNotFound)
		}
		if err != nil {
			return nil, err
		}
	}

	// 3. Acquire pessimistic row-level lock on target showtime ticket tier
	var invID, baseStr, minStr, maxStr, priceStr string
	var totalCap, remaining, version int
	var surgeEnabled bool
	err = tx.QueryRow(ctx, `
		SELECT id, total_capacity, remaining_capacity,
		       CASE WHEN base_price > 0 THEN base_price::text ELSE price::text END,
		       CASE WHEN min_price > 0 THEN min_price::text ELSE price::text END,
		       CASE WHEN max_price > 0 THEN max_price::text ELSE price::text END,
		       surge_enabled, version
		FROM ticket_inventory
		WHERE event_id = $1 AND showtime_id = $2 AND ticket_type = $3
		FOR UPDATE
	`, req.EventID, showtimeID, req.TicketType).Scan(&invID, &totalCap, &remaining, &baseStr, &minStr, &maxStr, &surgeEnabled, &version)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("%w: ticket type '%s' not found for this showtime", domain.ErrNotFound, req.TicketType)
	}
	if err != nil {
		return nil, err
	}

	if remaining < qty {
		return nil, &domain.StockConflictError{Remaining: remaining, Requested: qty}
	}

	// Compute dynamic unit price at lock time so checkout never drifts.
	priceStr, _, priceReason := ComputeDynamicPrice(baseStr, minStr, maxStr, totalCap, remaining, surgeEnabled)

	// 4. Lock specific selected seats (or auto-pick available seats for the tier/showtime)
	resID := generateID("res")
	seatLabels := make([]string, 0, qty)
	if len(req.SeatIDs) > 0 {
		rows, err := tx.Query(ctx, `
			SELECT id, label, status, ticket_type
			FROM event_seats
			WHERE event_id = $1 AND showtime_id = $2 AND (id = ANY($3) OR label = ANY($3))
			FOR UPDATE
		`, req.EventID, showtimeID, req.SeatIDs)
		if err != nil {
			return nil, err
		}
		var lockedIDs []string
		for rows.Next() {
			var sid, lbl, st, tt string
			if err := rows.Scan(&sid, &lbl, &st, &tt); err != nil {
				rows.Close()
				return nil, err
			}
			if tt != req.TicketType {
				rows.Close()
				return nil, fmt.Errorf("%w: seat %s belongs to %s, not %s", domain.ErrBadRequest, lbl, tt, req.TicketType)
			}
			if st != "AVAILABLE" {
				rows.Close()
				return nil, fmt.Errorf("%w: seat %s is %s", domain.ErrSeatUnavailable, lbl, st)
			}
			lockedIDs = append(lockedIDs, sid)
			seatLabels = append(seatLabels, lbl)
		}
		rows.Close()
		if len(lockedIDs) != len(req.SeatIDs) {
			return nil, fmt.Errorf("%w: one or more selected seats not found", domain.ErrNotFound)
		}
		if _, err := tx.Exec(ctx, `
			UPDATE event_seats
			SET status = 'HELD', reservation_id = $1, updated_at = NOW()
			WHERE id = ANY($2)
		`, resID, lockedIDs); err != nil {
			return nil, err
		}
	} else {
		rows, err := tx.Query(ctx, `
			SELECT id, label
			FROM event_seats
			WHERE event_id = $1 AND showtime_id = $2 AND ticket_type = $3 AND status = 'AVAILABLE'
			ORDER BY row_label ASC, seat_number ASC
			LIMIT $4
			FOR UPDATE SKIP LOCKED
		`, req.EventID, showtimeID, req.TicketType, qty)
		if err != nil {
			return nil, err
		}
		var lockedIDs []string
		for rows.Next() {
			var sid, lbl string
			if err := rows.Scan(&sid, &lbl); err != nil {
				rows.Close()
				return nil, err
			}
			lockedIDs = append(lockedIDs, sid)
			seatLabels = append(seatLabels, lbl)
		}
		rows.Close()
		if len(lockedIDs) > 0 {
			if _, err := tx.Exec(ctx, `
				UPDATE event_seats
				SET status = 'HELD', reservation_id = $1, updated_at = NOW()
				WHERE id = ANY($2)
			`, resID, lockedIDs); err != nil {
				return nil, err
			}
		}
	}

	// 5. Decrement stock with optimistic version guard inside the row lock
	newRemaining := remaining - qty
	newPriceStr, _, _ := ComputeDynamicPrice(baseStr, minStr, maxStr, totalCap, newRemaining, surgeEnabled)
	tag, err := tx.Exec(ctx, `
		UPDATE ticket_inventory
		SET remaining_capacity = remaining_capacity - $1,
		    price = $4::numeric(10,2),
		    version = version + 1,
		    updated_at = NOW()
		WHERE id = $2 AND version = $3 AND remaining_capacity >= $1
	`, qty, invID, version, newPriceStr)
	if err != nil {
		return nil, err
	}
	if tag.RowsAffected() == 0 {
		return nil, domain.ErrConflict
	}

	// 6. Insert PENDING reservation
	var idemPtr *string
	if req.IdempotencyKey != "" {
		idemPtr = &req.IdempotencyKey
	}
	seatLabelsJoined := strings.Join(seatLabels, ", ")

	var expiresAt time.Time
	err = tx.QueryRow(ctx, `
		INSERT INTO reservations (id, user_id, event_id, showtime_id, ticket_type, quantity, seat_labels, unit_price, status, expires_at, created_at, idempotency_key)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8::numeric(10,2), 'PENDING', NOW() + ($9 * INTERVAL '1 second'), NOW(), $10)
		RETURNING expires_at
	`, resID, uid, req.EventID, showtimeID, req.TicketType, qty, seatLabelsJoined, priceStr, expirySec, idemPtr).Scan(&expiresAt)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" && req.IdempotencyKey != "" {
			_ = tx.Rollback(ctx)
			if replayed, ok, lookupErr := s.lookupReservationByIdempotency(ctx, req.IdempotencyKey); lookupErr == nil && ok {
				return replayed, nil
			}
		}
		return nil, err
	}

	totalPrice := multiplyMoney(priceStr, qty)

	// 7. Write transactional outbox event in the same ACID commit
	payload, err := json.Marshal(map[string]any{
		"reservationId": resID,
		"userId":        uid,
		"eventId":       req.EventID,
		"showtimeId":    showtimeID,
		"ticketType":    req.TicketType,
		"quantity":      qty,
		"seatLabels":    seatLabels,
		"unitPrice":     priceStr,
		"totalPrice":    totalPrice,
		"expiresAt":     expiresAt.UTC().Format(time.RFC3339),
	})
	if err != nil {
		return nil, err
	}

	outboxID := generateID("evt")
	_, err = tx.Exec(ctx, `
		INSERT INTO outbox_events (id, aggregate_type, aggregate_id, event_type, payload, status, next_retry_at, created_at)
		VALUES ($1, 'reservation', $2, 'reservation.created', $3, 'PENDING', NOW(), NOW())
	`, outboxID, resID, payload)
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return &domain.ReserveResponse{
		ReservationID:  resID,
		UserID:         uid,
		UserName:       userName,
		EventID:        req.EventID,
		ShowtimeID:     showtimeID,
		ShowtimeLabel:  showtimeLabel,
		EventTitle:     eventTitle,
		TicketType:     req.TicketType,
		Quantity:       qty,
		SeatLabels:     seatLabels,
		PricePerTicket: priceStr,
		TotalPrice:     totalPrice,
		PriceReason:    priceReason,
		Status:         "PENDING",
		ExpiresAt:      expiresAt,
		Replayed:       false,
	}, nil
}

func (s *Store) lookupReservationByIdempotency(ctx context.Context, key string) (*domain.ReserveResponse, bool, error) {
	var r domain.ReserveResponse
	var seatsRaw string
	err := s.pool.QueryRow(ctx, `
		SELECT id, user_id, event_id, COALESCE(showtime_id, ''), ticket_type, quantity, COALESCE(seat_labels, ''), status, expires_at
		FROM reservations
		WHERE idempotency_key = $1
	`, key).Scan(&r.ReservationID, &r.UserID, &r.EventID, &r.ShowtimeID, &r.TicketType, &r.Quantity, &seatsRaw, &r.Status, &r.ExpiresAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	if seatsRaw != "" {
		for _, part := range strings.Split(seatsRaw, ",") {
			if s := strings.TrimSpace(part); s != "" {
				r.SeatLabels = append(r.SeatLabels, s)
			}
		}
	}
	r.Message = "Reservation retrieved from idempotency key"
	r.Replayed = true
	return &r, true, nil
}

// Checkout idempotently finalizes payment for an active reservation, marks seats SOLD, and records order + outbox event.
func (s *Store) Checkout(ctx context.Context, reservationID string, req domain.CheckoutRequest) (*domain.CheckoutResponse, error) {
	if strings.TrimSpace(reservationID) == "" {
		return nil, fmt.Errorf("%w: reservationId is required", domain.ErrBadRequest)
	}

	if existing, ok, err := s.lookupOrderByReservation(ctx, reservationID); err != nil {
		return nil, err
	} else if ok {
		return existing, nil
	}

	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var userID, eventID, showtimeID, eventTitle, ticketType, seatLabels, status, priceStr string
	var quantity int
	var expiresAt time.Time

	err = tx.QueryRow(ctx, `
		SELECT r.user_id, r.event_id, COALESCE(r.showtime_id, ''), e.title, r.ticket_type, r.quantity, COALESCE(r.seat_labels, ''),
		       r.status, r.expires_at,
		       CASE WHEN r.unit_price > 0 THEN r.unit_price::text ELSE ti.price::text END
		FROM reservations r
		JOIN events e ON e.id = r.event_id
		JOIN ticket_inventory ti ON ti.event_id = r.event_id AND ti.showtime_id = r.showtime_id AND ti.ticket_type = r.ticket_type
		WHERE r.id = $1
		FOR UPDATE OF r
	`, reservationID).Scan(&userID, &eventID, &showtimeID, &eventTitle, &ticketType, &quantity, &seatLabels, &status, &expiresAt, &priceStr)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("%w: reservation not found", domain.ErrNotFound)
	}
	if err != nil {
		return nil, err
	}

	if req.UserID != "" && userID != req.UserID {
		return nil, fmt.Errorf("%w: reservation belongs to a different user", domain.ErrForbidden)
	}

	if status == "PAID" {
		_ = tx.Rollback(ctx)
		if existing, ok, lookupErr := s.lookupOrderByReservation(ctx, reservationID); lookupErr == nil && ok {
			return existing, nil
		}
		return nil, domain.ErrConflict
	}

	if status == "EXPIRED" || !expiresAt.After(time.Now()) {
		return nil, domain.ErrReservationExpired
	}

	if status != "PENDING" {
		return nil, fmt.Errorf("%w: invalid reservation status for checkout: %s", domain.ErrBadRequest, status)
	}

	orderID := generateID("ord")
	payRef := req.PaymentReference
	if payRef == "" {
		payRef = generateID("pay")
	}
	totalAmount := multiplyMoney(priceStr, quantity)

	var createdAt time.Time
	err = tx.QueryRow(ctx, `
		INSERT INTO orders (id, reservation_id, user_id, event_id, showtime_id, ticket_type, quantity, seat_labels, amount, status, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, 'PAID', NOW())
		RETURNING created_at
	`, orderID, reservationID, userID, eventID, showtimeID, ticketType, quantity, seatLabels, totalAmount).Scan(&createdAt)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			_ = tx.Rollback(ctx)
			if existing, ok, lookupErr := s.lookupOrderByReservation(ctx, reservationID); lookupErr == nil && ok {
				return existing, nil
			}
		}
		return nil, err
	}

	if _, err := tx.Exec(ctx, `
		UPDATE reservations
		SET status = 'PAID', paid_at = NOW(), payment_reference = $1
		WHERE id = $2
	`, payRef, reservationID); err != nil {
		return nil, err
	}

	if _, err := tx.Exec(ctx, `
		UPDATE event_seats
		SET status = 'SOLD', updated_at = NOW()
		WHERE reservation_id = $1
	`, reservationID); err != nil {
		return nil, err
	}

	payload, err := json.Marshal(map[string]any{
		"orderId":          orderID,
		"reservationId":    reservationID,
		"userId":           userID,
		"eventId":          eventID,
		"showtimeId":       showtimeID,
		"ticketType":       ticketType,
		"quantity":         quantity,
		"seatLabels":       seatLabels,
		"amount":           totalAmount,
		"paymentReference": payRef,
		"paidAt":           time.Now().UTC().Format(time.RFC3339),
	})
	if err != nil {
		return nil, err
	}

	outboxID := generateID("evt")
	if _, err := tx.Exec(ctx, `
		INSERT INTO outbox_events (id, aggregate_type, aggregate_id, event_type, payload, status, next_retry_at, created_at)
		VALUES ($1, 'order', $2, 'order.confirmed', $3, 'PENDING', NOW(), NOW())
	`, outboxID, orderID, payload); err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return &domain.CheckoutResponse{
		Message:          "Checkout successful! Tickets confirmed.",
		OrderID:          orderID,
		ReservationID:    reservationID,
		UserID:           userID,
		EventID:          eventID,
		ShowtimeID:       showtimeID,
		EventTitle:       eventTitle,
		TicketType:       ticketType,
		Quantity:         quantity,
		SeatLabels:       seatLabels,
		Amount:           totalAmount,
		PaymentReference: payRef,
		Status:           "PAID",
		CreatedAt:        createdAt,
		Replayed:         false,
	}, nil
}

func (s *Store) lookupOrderByReservation(ctx context.Context, reservationID string) (*domain.CheckoutResponse, bool, error) {
	var resp domain.CheckoutResponse
	err := s.pool.QueryRow(ctx, `
		SELECT o.id, o.reservation_id, o.user_id, o.event_id, COALESCE(o.showtime_id, ''), e.title, o.ticket_type, o.quantity, COALESCE(o.seat_labels, ''), o.amount::text, o.status, o.created_at
		FROM orders o
		JOIN events e ON e.id = o.event_id
		WHERE o.reservation_id = $1
	`, reservationID).Scan(
		&resp.OrderID,
		&resp.ReservationID,
		&resp.UserID,
		&resp.EventID,
		&resp.ShowtimeID,
		&resp.EventTitle,
		&resp.TicketType,
		&resp.Quantity,
		&resp.SeatLabels,
		&resp.Amount,
		&resp.Status,
		&resp.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	resp.Message = "Order already completed (idempotent)"
	resp.Replayed = true
	return &resp, true, nil
}

// ListOrders returns confirmed orders optionally filtered by userID.
func (s *Store) ListOrders(ctx context.Context, userID string) ([]domain.OrderItem, error) {
	var userFilter *string
	if strings.TrimSpace(userID) != "" {
		userFilter = &userID
	}

	rows, err := s.pool.Query(ctx, `
		SELECT o.id, o.reservation_id, o.user_id, u.name, o.event_id, COALESCE(o.showtime_id, ''),
		       COALESCE(es.slot_label || ' · ' || es.format_label, ''), e.title, COALESCE(e.venue, ''), e.city,
		       o.ticket_type, o.quantity, COALESCE(o.seat_labels, ''), o.amount::text, o.status, o.created_at
		FROM orders o
		JOIN events e ON e.id = o.event_id
		JOIN users u ON u.id = o.user_id
		LEFT JOIN event_showtimes es ON es.id = o.showtime_id
		WHERE ($1::text IS NULL OR o.user_id = $1)
		ORDER BY o.created_at DESC
	`, userFilter)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	orders := make([]domain.OrderItem, 0)
	for rows.Next() {
		var o domain.OrderItem
		if err := rows.Scan(
			&o.ID,
			&o.ReservationID,
			&o.UserID,
			&o.UserName,
			&o.EventID,
			&o.ShowtimeID,
			&o.ShowtimeLabel,
			&o.EventTitle,
			&o.Venue,
			&o.City,
			&o.TicketType,
			&o.Quantity,
			&o.SeatLabels,
			&o.Amount,
			&o.Status,
			&o.CreatedAt,
		); err != nil {
			return nil, err
		}
		orders = append(orders, o)
	}
	return orders, rows.Err()
}

// GetOrder looks up a single order by ID.
func (s *Store) GetOrder(ctx context.Context, id string) (*domain.OrderItem, error) {
	var o domain.OrderItem
	err := s.pool.QueryRow(ctx, `
		SELECT o.id, o.reservation_id, o.user_id, u.name, o.event_id, COALESCE(o.showtime_id, ''),
		       COALESCE(es.slot_label || ' · ' || es.format_label, ''), e.title, COALESCE(e.venue, ''), e.city,
		       o.ticket_type, o.quantity, COALESCE(o.seat_labels, ''), o.amount::text, o.status, o.created_at
		FROM orders o
		JOIN events e ON e.id = o.event_id
		JOIN users u ON u.id = o.user_id
		LEFT JOIN event_showtimes es ON es.id = o.showtime_id
		WHERE o.id = $1
	`, id).Scan(
		&o.ID,
		&o.ReservationID,
		&o.UserID,
		&o.UserName,
		&o.EventID,
		&o.ShowtimeID,
		&o.ShowtimeLabel,
		&o.EventTitle,
		&o.Venue,
		&o.City,
		&o.TicketType,
		&o.Quantity,
		&o.SeatLabels,
		&o.Amount,
		&o.Status,
		&o.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &o, nil
}

// ExpirePendingReservations sweeps timed-out holds using FOR UPDATE SKIP LOCKED and frees seats + stock.
func (s *Store) ExpirePendingReservations(ctx context.Context) (*domain.ExpireResult, error) {
	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	rows, err := tx.Query(ctx, `
		SELECT id, event_id, COALESCE(showtime_id, ''), ticket_type, quantity
		FROM reservations
		WHERE status = 'PENDING' AND expires_at <= NOW()
		FOR UPDATE SKIP LOCKED
	`)
	if err != nil {
		return nil, err
	}

	type expiredRow struct {
		id         string
		eventID    string
		showtimeID string
		ticketType string
		quantity   int
	}
	var batch []expiredRow
	for rows.Next() {
		var r expiredRow
		if err := rows.Scan(&r.id, &r.eventID, &r.showtimeID, &r.ticketType, &r.quantity); err != nil {
			rows.Close()
			return nil, err
		}
		batch = append(batch, r)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}

	restored := make([]domain.RestoredReservation, 0, len(batch))
	for _, r := range batch {
		if _, err := tx.Exec(ctx, `UPDATE reservations SET status = 'EXPIRED' WHERE id = $1`, r.id); err != nil {
			return nil, err
		}

		if _, err := tx.Exec(ctx, `
			UPDATE event_seats
			SET status = 'AVAILABLE', reservation_id = NULL, updated_at = NOW()
			WHERE reservation_id = $1
		`, r.id); err != nil {
			return nil, err
		}

		if _, err := tx.Exec(ctx, `
			UPDATE ticket_inventory
			SET remaining_capacity = LEAST(total_capacity, remaining_capacity + $1),
			    version = version + 1,
			    updated_at = NOW()
			WHERE event_id = $2 AND showtime_id = $3 AND ticket_type = $4
		`, r.quantity, r.eventID, r.showtimeID, r.ticketType); err != nil {
			return nil, err
		}

		payload, err := json.Marshal(map[string]any{
			"reservationId": r.id,
			"eventId":       r.eventID,
			"ticketType":    r.ticketType,
			"quantity":      r.quantity,
		})
		if err != nil {
			return nil, err
		}

		outboxID := generateID("evt")
		if _, err := tx.Exec(ctx, `
			INSERT INTO outbox_events (id, aggregate_type, aggregate_id, event_type, payload, status, next_retry_at, created_at)
			VALUES ($1, 'reservation', $2, 'reservation.expired', $3, 'PENDING', NOW(), NOW())
		`, outboxID, r.id, payload); err != nil {
			return nil, err
		}

		restored = append(restored, domain.RestoredReservation{
			ReservationID: r.id,
			TicketType:    r.ticketType,
			Quantity:      r.quantity,
		})
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return &domain.ExpireResult{
		Message:      "Expiration sweep completed",
		ExpiredCount: len(restored),
		Restored:     restored,
	}, nil
}

// UpdatePricing updates dynamic pricing rules for a single event tier from the Admin panel.
func (s *Store) UpdatePricing(ctx context.Context, req domain.PricingUpdateRequest) (*domain.EventTier, error) {
	if req.EventID == "" || req.TicketType == "" || req.BasePrice <= 0 {
		return nil, fmt.Errorf("%w: eventId, ticketType, and positive basePrice are required", domain.ErrBadRequest)
	}
	maxPrice := req.MaxPrice
	if maxPrice < req.BasePrice {
		maxPrice = req.BasePrice * 1.6
	}

	tag, err := s.pool.Exec(ctx, `
		UPDATE ticket_inventory
		SET base_price = $3::numeric(10,2),
		    min_price = $3::numeric(10,2),
		    max_price = $4::numeric(10,2),
		    price = $3::numeric(10,2),
		    surge_enabled = $5,
		    version = version + 1,
		    updated_at = NOW()
		WHERE event_id = $1 AND ticket_type = $2 AND ($6::text = '' OR showtime_id = $6::text)
	`, req.EventID, req.TicketType, req.BasePrice, maxPrice, req.SurgeEnabled, req.ShowtimeID)
	if err != nil {
		return nil, err
	}
	if tag.RowsAffected() == 0 {
		return nil, domain.ErrNotFound
	}

	tiers, err := s.GetEvent(ctx, req.EventID)
	if err != nil {
		return nil, err
	}
	for i := range tiers {
		if tiers[i].TicketType == req.TicketType {
			return &tiers[i], nil
		}
	}
	return nil, domain.ErrNotFound
}

// AdminReset clears transient orders/reservations/outbox rows and restores full inventory & seats.
func (s *Store) AdminReset(ctx context.Context) error {
	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	for _, stmt := range []string{
		`DELETE FROM orders`,
		`DELETE FROM reservations`,
		`DELETE FROM outbox_events`,
		`UPDATE event_seats SET status = 'AVAILABLE', reservation_id = NULL, updated_at = NOW()`,
		`UPDATE ticket_inventory SET remaining_capacity = total_capacity, price = CASE WHEN base_price > 0 THEN base_price ELSE price END, version = 0, updated_at = NOW()`,
	} {
		if _, err := tx.Exec(ctx, stmt); err != nil {
			return err
		}
	}

	return tx.Commit(ctx)
}

// LoadTelemetryState fetches the persisted ops_telemetry_state JSON payload if present.
func (s *Store) LoadTelemetryState(ctx context.Context) ([]byte, error) {
	var raw []byte
	err := s.pool.QueryRow(ctx, `SELECT state FROM ops_telemetry_state WHERE id = 'global'`).Scan(&raw)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return raw, err
}

// SaveTelemetryState checkpoints serialized ops telemetry state across Eco dyno sleeps and restarts.
func (s *Store) SaveTelemetryState(ctx context.Context, state []byte) error {
	if len(state) == 0 {
		return nil
	}
	_, err := s.pool.Exec(ctx, `
		INSERT INTO ops_telemetry_state (id, state, updated_at)
		VALUES ('global', $1::jsonb, NOW())
		ON CONFLICT (id) DO UPDATE
		SET state = EXCLUDED.state,
		    updated_at = NOW()
	`, state)
	return err
}

func multiplyMoney(priceStr string, qty int) string {
	cents := parseMoneyCents(priceStr) * int64(qty)
	return formatCents(cents)
}

func parseMoneyCents(priceStr string) int64 {
	parsed, err := strconv.ParseFloat(strings.TrimSpace(priceStr), 64)
	if err != nil {
		return 0
	}
	return int64(math.Round(parsed * 100))
}

func formatCents(cents int64) string {
	return fmt.Sprintf("%.2f", float64(cents)/100.0)
}
