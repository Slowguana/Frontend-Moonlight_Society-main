package request

import (
	"github.com/google/uuid"
)

type ThresholdUpdateRequest struct {
	EventId                 *uuid.UUID `gorm:"type:uuid"  json:"event_id"`
	ClientUpperBoundInCents *int64     `gorm:"type:money" json:"client_upper_bound_in_cents"`
	CurrentTypeOfTicketId   *uuid.UUID `gorm:"type:uuid"  json:"current_type_of_ticket_id"`
}
