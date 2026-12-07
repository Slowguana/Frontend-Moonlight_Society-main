package request_create

import (
	"errors"
	"fmt"

	"github.com/jackc/pgtype"

	"backend/api/models"
)

// ThresholdEntry represents a single item in the array
type ThresholdEntry struct {
	Min          int32  `json:"min"`
	Max          *int32 `json:"max"` // Pointer so we can check if it's null/omitted
	PriceInCents int64  `json:"price_in_cents"`
}

// CreateTicketThresholdsRequest is the main DTO for the array of thresholds
type CreateTicketThresholdsRequest struct {
	Ranges []ThresholdEntry `json:"ranges"`
}

// Validate checks that only the last threshold has a null (unbounded) Max
func (req *CreateTicketThresholdsRequest) Validate() error {
	if len(req.Ranges) == 0 {
		return errors.New("at least one threshold is required")
	}

	// 1. Verify we start at 0
	if req.Ranges[0].Min != 0 {
		return errors.New("the first threshold must start at 0")
	}

	var expectedMin int32 = 0

	for i, t := range req.Ranges {
		isLast := i == len(req.Ranges)-1

		// 2. Check for gaps or overlaps
		if t.Min != expectedMin {
			return fmt.Errorf(
				"gap or overlap detected at index % d: expected min % d, got % d",
				i,
				expectedMin,
				t.Min,
			)
		}

		if t.Max == nil {
			// 3. Ensure infinity is only at the end
			if !isLast {
				return errors.New("only the final threshold can be unbounded (null max)")
			}
		} else {
			// 4. Ensure range is logically valid (min < max)
			if *t.Max <= t.Min {
				return fmt.Errorf("invalid range at index % d: max (% d) must be greater than min (% d)", i, *t.Max, t.Min)
			}
			// Update expectedMin for the next iteration
			expectedMin = *t.Max
		}
	}

	// 5. Verify it covers [0, infinity)
	lastItem := req.Ranges[len(req.Ranges)-1]
	if lastItem.Max != nil {
		return errors.New(
			"the final threshold must be unbounded (max: null) to cover up to infinity",
		)
	}

	return nil
}

// ToModels converts the DTO slice into a slice of model.Threshold
func (req *CreateTicketThresholdsRequest) ToModels() []models.Threshold {
	var thresholdModels []models.Threshold

	for _, t := range req.Ranges {
		tr := pgtype.Int4range{
			Lower:     pgtype.Int4{Int: t.Min, Status: pgtype.Present},
			LowerType: pgtype.Inclusive,
			Status:    pgtype.Present,
		}

		if t.Max == nil {
			// Set as Unbounded (UpperType = 'None' in pgtype)
			tr.UpperType = pgtype.Unbounded
		} else {
			tr.Upper = pgtype.Int4{Int: *t.Max, Status: pgtype.Present}
			tr.UpperType = pgtype.Exclusive // Standard range behavior [min, max)
		}

		thresholdModels = append(thresholdModels, models.Threshold{
			TicketRange:  tr,
			PriceInCents: t.PriceInCents,
		})
	}

	return thresholdModels
}
