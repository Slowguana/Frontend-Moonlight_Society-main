package swagger_response

import "backend/api/models"

type TypeOfTicketResponse struct {
	Message      string              `json:"message"         example:"Type of Ticket retrieved successfully"`
	Error        *string             `json:"error,omitempty"`
	TypeOfTicket models.TypeOfTicket `json:"type_of_ticket"`
}
