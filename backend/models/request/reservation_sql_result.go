package request

import (
	"time"

	"github.com/google/uuid"

	"backend/api/models"
)

// ReservationResult defines the structure for the data returned from the reserve_tickets function.
// It's used to map the columns from the function's result set.
type ReservationResult struct {
	ReservationID uuid.UUID `gorm:"column:reservation_id" json:"reservation_id"`
	PriceInCents  int64     `gorm:"column:price_in_cents" json:"price_in_cents"`
	ExpiresAt     time.Time `gorm:"column:expires_at"     json:"expires_at"`

	Reservation models.TicketReservation `json:"reservation"`
}
