package request_create

import (
	"github.com/google/uuid"

	"backend/api/models"
)

// TypeOfTicketCreateRequest is the Data Transfer Object (DTO) for creating a new TypeOfTicket.
// It contains all the fields a client is required to provide.
type TypeOfTicketCreateRequest struct {
	Name       string                        `json:"name"       binding:"required"`
	EventId    uuid.UUID                     `json:"event_id"   binding:"required"` // The ID of the parent Event
	Thresholds CreateTicketThresholdsRequest `json:"thresholds" binding:"required"`
}

// ToModel maps the DTO fields into the models.TypeOfTicket structure.
func (req *TypeOfTicketCreateRequest) ToModel() (models.TypeOfTicket, []models.Threshold) {
	// Fields like 'ID', 'CreatedAt', 'UpdatedAt', 'TicketsSoldCount',
	// 'TicketsReservedCount', and 'CurrentThresholdId' are omitted as they
	// are typically generated or managed by the service layer/database upon creation.
	return models.TypeOfTicket{
		Name:    req.Name,
		EventId: req.EventId,
	}, req.Thresholds.ToModels()
}
