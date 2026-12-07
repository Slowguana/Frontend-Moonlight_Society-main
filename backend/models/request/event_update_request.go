package request

import (
	"time"
)

type EventUpdateRequest struct {
	// The fields are defined as pointers so they can be nil
	// if the user doesn't include them in the JSON request body.

	// Use pointer to string for optional string fields
	Name        *string `json:"name"`
	Location    *string `json:"location"`
	Description *string `json:"description"`
	Banner      *string `json:"banner"`
	Regulation  *string `json:"regulation"`

	// Use pointer to time.Time for the optional time field
	TimeOfEvent *time.Time `json:"time_of_event"` // Note: Matches the original `json:"data"` tag
}
