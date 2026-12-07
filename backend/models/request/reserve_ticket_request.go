package request

import (
	"github.com/google/uuid"
)

type ReserveTicketRequest struct {
	TypeOfTicketID uuid.UUID `json:"type_of_ticket_id"`
	Quantity       int       `json:"quantity"`
}
