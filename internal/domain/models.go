package domain

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

var (
	ErrNotFound           = errors.New("resource not found")
	ErrBadRequest         = errors.New("invalid request")
	ErrForbidden          = errors.New("forbidden")
	ErrUserBlocked        = errors.New("user is blocked from purchasing tickets")
	ErrSaleNotActive      = errors.New("ticket sale is not active")
	ErrInsufficientStock  = errors.New("insufficient ticket inventory")
	ErrSeatUnavailable    = errors.New("one or more selected seats are no longer available")
	ErrConflict           = errors.New("optimistic concurrency conflict")
	ErrReservationExpired = errors.New("reservation has expired")
)

// StockConflictError carries remaining vs requested counts for HTTP 409 responses.
type StockConflictError struct {
	Remaining int
	Requested int
}

func (e *StockConflictError) Error() string {
	return fmt.Sprintf("insufficient ticket inventory: remaining=%d requested=%d", e.Remaining, e.Requested)
}

func (e *StockConflictError) Is(target error) bool {
	return target == ErrInsufficientStock
}

// User represents a buyer account.
type User struct {
	ID        string    `json:"id"`
	Email     string    `json:"email"`
	Name      string    `json:"name"`
	IsBlocked bool      `json:"is_blocked"`
	CreatedAt time.Time `json:"created_at"`
}

// Showtime represents a selectable showtime & format slot for an event.
type Showtime struct {
	ID          string    `json:"id"`
	EventID     string    `json:"eventId"`
	SlotLabel   string    `json:"slotLabel"`
	FormatLabel string    `json:"formatLabel"`
	StartsAt    time.Time `json:"startsAt"`
	SortOrder   int       `json:"sortOrder"`
}

// EventTier mirrors event_inventory_view plus live dynamic pricing metadata.
type EventTier struct {
	EventID           string    `json:"event_id"`
	Title             string    `json:"title"`
	Category          string    `json:"category"`
	City              string    `json:"city"`
	Venue             string    `json:"venue"`
	PosterGradient    string    `json:"poster_gradient"`
	ImageURL          string    `json:"image_url"`
	BadgeLabel        string    `json:"badge_label"`
	SeatLayout        string    `json:"seat_layout"`
	ShowtimeID        string    `json:"showtime_id"`
	SlotLabel         string    `json:"slot_label,omitempty"`
	FormatLabel       string    `json:"format_label,omitempty"`
	StartsAt          time.Time `json:"starts_at"`
	TicketType        string    `json:"ticket_type"`
	TotalCapacity     int       `json:"total_capacity"`
	RemainingCapacity int       `json:"remaining_capacity"`
	BasePrice         string    `json:"base_price"`
	Price             string    `json:"price"` // effective dynamic price
	MinPrice          string    `json:"min_price"`
	MaxPrice          string    `json:"max_price"`
	SurgeEnabled      bool      `json:"surge_enabled"`
	SurgePct          int       `json:"surge_pct"`
	PriceReason       string    `json:"price_reason"`
}

// EventSummary groups an event with its primary showtime tiers and aggregated availability.
type EventSummary struct {
	EventID        string      `json:"eventId"`
	Title          string      `json:"title"`
	Description    string      `json:"description"`
	Category       string      `json:"category"`
	City           string      `json:"city"`
	Venue          string      `json:"venue"`
	PosterGradient string      `json:"posterGradient"`
	ImageURL       string      `json:"imageUrl"`
	BadgeLabel     string      `json:"badgeLabel"`
	SeatLayout     string      `json:"seatLayout"`
	StartsAt       time.Time   `json:"startsAt"`
	LowestPrice    string      `json:"lowestPrice"`
	TotalRemaining int         `json:"totalRemaining"`
	TotalCapacity  int         `json:"totalCapacity"`
	ShowtimesCount int         `json:"showtimesCount"`
	Tiers          []EventTier `json:"tiers"`
}

// Seat represents an individual seat on an event showtime's interactive seat map.
type Seat struct {
	ID            string  `json:"id"`
	EventID       string  `json:"eventId"`
	ShowtimeID    string  `json:"showtimeId"`
	TicketType    string  `json:"ticketType"`
	RowLabel      string  `json:"rowLabel"`
	SeatNumber    int     `json:"seatNumber"`
	Label         string  `json:"label"`
	Status        string  `json:"status"` // AVAILABLE | HELD | SOLD
	IsBestSeat    bool    `json:"isBestSeat"`
	SeatKind      string  `json:"seatKind"` // STANDARD | ACCESSIBLE
	ReservationID *string `json:"reservationId,omitempty"`
	Price         string  `json:"price"`
}

// EventSeatsResponse bundles showtimes, active showtime pricing tiers, and seats for an event.
type EventSeatsResponse struct {
	Event            EventSummary `json:"event"`
	Showtimes        []Showtime   `json:"showtimes"`
	ActiveShowtimeID string       `json:"activeShowtimeId"`
	Tiers            []EventTier  `json:"tiers"`
	Seats            []Seat       `json:"seats"`
}

// ReserveRequest represents POST /api/reserve payload.
type ReserveRequest struct {
	UserID           string   `json:"userId"`
	EventID          string   `json:"eventId"`
	ShowtimeID       string   `json:"showtimeId,omitempty"`
	TicketType       string   `json:"ticketType"`
	Quantity         int      `json:"quantity"`
	SeatIDs          []string `json:"seatIds,omitempty"`
	IdempotencyKey   string   `json:"idempotencyKey"`
	ExpiresInSeconds int      `json:"expiresInSeconds"`
}

// ReserveResponse represents the created or replayed reservation payload.
type ReserveResponse struct {
	Message        string    `json:"message,omitempty"`
	ReservationID  string    `json:"reservationId"`
	UserID         string    `json:"userId"`
	UserName       string    `json:"userName,omitempty"`
	EventID        string    `json:"eventId"`
	ShowtimeID     string    `json:"showtimeId,omitempty"`
	ShowtimeLabel  string    `json:"showtimeLabel,omitempty"`
	EventTitle     string    `json:"eventTitle,omitempty"`
	TicketType     string    `json:"ticketType"`
	Quantity       int       `json:"quantity"`
	SeatLabels     []string  `json:"seatLabels,omitempty"`
	PricePerTicket string    `json:"pricePerTicket,omitempty"`
	TotalPrice     string    `json:"totalPrice,omitempty"`
	PriceReason    string    `json:"priceReason,omitempty"`
	Status         string    `json:"status"`
	ExpiresAt      time.Time `json:"expiresAt"`
	Replayed       bool      `json:"-"`
}

// ReservationItem represents a reservation row returned by GET /api/reservations.
type ReservationItem struct {
	ReservationID  string    `json:"reservationId"`
	UserID         string    `json:"userId"`
	UserName       string    `json:"userName"`
	UserEmail      string    `json:"userEmail"`
	EventID        string    `json:"eventId"`
	ShowtimeID     string    `json:"showtimeId,omitempty"`
	ShowtimeLabel  string    `json:"showtimeLabel,omitempty"`
	EventTitle     string    `json:"eventTitle"`
	TicketType     string    `json:"ticketType"`
	Quantity       int       `json:"quantity"`
	SeatLabels     string    `json:"seatLabels"`
	PricePerTicket string    `json:"pricePerTicket"`
	TotalPrice     string    `json:"totalPrice"`
	Status         string    `json:"status"`
	ExpiresAt      time.Time `json:"expiresAt"`
	CreatedAt      time.Time `json:"createdAt"`
}

// ReservationDetail represents GET /api/reservations/{id}.
type ReservationDetail struct {
	ID               string     `json:"id"`
	UserID           string     `json:"user_id"`
	UserName         string     `json:"user_name"`
	EventID          string     `json:"event_id"`
	ShowtimeID       string     `json:"showtime_id,omitempty"`
	EventTitle       string     `json:"event_title"`
	TicketType       string     `json:"ticket_type"`
	Quantity         int        `json:"quantity"`
	SeatLabels       string     `json:"seat_labels"`
	PricePerTicket   string     `json:"price_per_ticket"`
	Status           string     `json:"status"`
	ExpiresAt        time.Time  `json:"expires_at"`
	CreatedAt        time.Time  `json:"created_at"`
	PaidAt           *time.Time `json:"paid_at,omitempty"`
	PaymentReference *string    `json:"payment_reference,omitempty"`
}

// CheckoutRequest represents POST /api/checkout/{reservationId} payload.
type CheckoutRequest struct {
	UserID           string `json:"userId"`
	PaymentReference string `json:"paymentReference"`
	IdempotencyKey   string `json:"idempotencyKey"`
}

// CheckoutResponse represents a confirmed or idempotently replayed order.
type CheckoutResponse struct {
	Message          string    `json:"message"`
	OrderID          string    `json:"orderId"`
	ReservationID    string    `json:"reservationId"`
	UserID           string    `json:"userId"`
	EventID          string    `json:"eventId"`
	ShowtimeID       string    `json:"showtimeId,omitempty"`
	EventTitle       string    `json:"eventTitle,omitempty"`
	TicketType       string    `json:"ticketType"`
	Quantity         int       `json:"quantity"`
	SeatLabels       string    `json:"seatLabels,omitempty"`
	Amount           string    `json:"amount"`
	PaymentReference string    `json:"paymentReference,omitempty"`
	Status           string    `json:"status"`
	CreatedAt        time.Time `json:"createdAt"`
	Replayed         bool      `json:"-"`
}

// OrderItem matches the order fields consumed by the React frontend.
type OrderItem struct {
	ID            string    `json:"id"`
	ReservationID string    `json:"reservation_id"`
	UserID        string    `json:"user_id"`
	UserName      string    `json:"user_name,omitempty"`
	EventID       string    `json:"event_id"`
	ShowtimeID    string    `json:"showtime_id,omitempty"`
	ShowtimeLabel string    `json:"showtime_label,omitempty"`
	EventTitle    string    `json:"event_title"`
	Venue         string    `json:"venue,omitempty"`
	City          string    `json:"city,omitempty"`
	TicketType    string    `json:"ticket_type"`
	Quantity      int       `json:"quantity"`
	SeatLabels    string    `json:"seat_labels,omitempty"`
	Amount        string    `json:"amount"`
	Status        string    `json:"status"`
	CreatedAt     time.Time `json:"created_at"`
}

// OutboxEvent models an atomic domain event queued for async delivery.
type OutboxEvent struct {
	ID            string          `json:"id"`
	AggregateType string          `json:"aggregate_type"`
	AggregateID   string          `json:"aggregate_id"`
	EventType     string          `json:"event_type"`
	Payload       json.RawMessage `json:"payload"`
	Status        string          `json:"status"`
	Attempts      int             `json:"attempts"`
	MaxAttempts   int             `json:"max_attempts"`
	NextRetryAt   time.Time       `json:"next_retry_at"`
	LastError     *string         `json:"last_error,omitempty"`
	CreatedAt     time.Time       `json:"created_at"`
	PublishedAt   *time.Time      `json:"published_at,omitempty"`
}

// RestoredReservation summarizes an expired hold released back into inventory.
type RestoredReservation struct {
	ReservationID string `json:"reservationId"`
	TicketType    string `json:"ticketType"`
	Quantity      int    `json:"quantity"`
}

// ExpireResult is returned by POST /api/worker/expire-now.
type ExpireResult struct {
	Message      string                `json:"message"`
	ExpiredCount int                   `json:"expiredCount"`
	Restored     []RestoredReservation `json:"restored"`
}

// PricingUpdateRequest updates base price or dynamic surge rules from the Admin panel.
type PricingUpdateRequest struct {
	EventID      string  `json:"eventId"`
	ShowtimeID   string  `json:"showtimeId,omitempty"`
	TicketType   string  `json:"ticketType"`
	BasePrice    float64 `json:"basePrice"`
	MaxPrice     float64 `json:"maxPrice"`
	SurgeEnabled bool    `json:"surgeEnabled"`
}
