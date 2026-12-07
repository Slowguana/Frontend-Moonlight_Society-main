package swagger_response

import "backend/api/models"

type PaginatedEventsResponse struct {
	Message string         `json:"message"         example:"Events successfully retrieved"`
	Error   *string        `json:"error,omitempty"`
	Events  []models.Event `json:"events"`
}

type EventResponse struct {
	Message string       `json:"message"         example:"Event retrieved successfully"`
	Error   *string      `json:"error,omitempty"`
	Event   models.Event `json:"event"`
}

type ValidationErrorResponse struct {
	Message string  `json:"message"        example:"Validation failed for request body"`
	Error   any     `json:"error"          example:'[{"field":"name","tag":"required","value":""}]'` // This should match what utils.FormatValidationError returns
	Data    *string `json:"data,omitempty"`
}
