package service

import (
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgtype"
	"gorm.io/gorm"

	"backend/api/models"
	"backend/api/models/request"
	"backend/api/utils"
)

// VolunteerService provides methods for interacting with the Volunteer model.
type ThresholdService struct {
	db *gorm.DB
}

// NewVolunteerService creates and returns a new instance of VolunteerService.
func NewThresholdService(db *gorm.DB) *ThresholdService {
	return &ThresholdService{db: db}
}

// func (s *ThresholdService) checkRangeValidity(eventId uuid.UUID) (bool, error) {
// 	var ranges []models.Threshold
// 	err := s.db.Where("event_id = ?", eventId).Order("sequence ASC").Find(&ranges).Error
// 	if err != nil {
// 		return false, err
// 	}
//
// 	if len(ranges) == 0 {
// 		return false, nil
// 	}
//
// 	firstRange := ranges[0].TicketRange
// 	if firstRange.Lower.Int != 0 || firstRange.LowerType != pgtype.Inclusive {
// 		return false, nil
// 	}
//
// 	for i := 1; i < len(ranges); i++ {
// 		prev := ranges[i-1].TicketRange
// 		current := ranges[i].TicketRange
//
// 		if prev.Upper.Int != current.Lower.Int {
// 			return false, nil
// 		}
//
// 		if prev.UpperType != pgtype.Exclusive || current.LowerType != pgtype.Inclusive {
// 			return false, nil
// 		}
// 	}
//
// 	lastRange := ranges[len(ranges)-1].TicketRange
// 	if lastRange.UpperType != pgtype.Unbounded {
// 		return false, nil
// 	}
//
// 	return true, nil
// }
//
// func (s *ThresholdService) repairRange(tx *gorm.DB, eventId uuid.UUID) (bool, error) {
// 	valid, err := s.checkRangeValidity(eventId)
// 	if err != nil {
// 		return false, err
// 	}
// 	if valid {
// 		return false, nil
// 	}
//
// 	err = tx.Transaction(func(tx2 *gorm.DB) error {
// 		var thresholds []models.Threshold
//
// 		if err := tx2.Where("event_id", eventId).Order("sequence ASC").Find(&thresholds).Error; err != nil {
// 			return err
// 		}
//
// 		if len(thresholds) == 0 {
// 			return nil
// 		}
//
// 		for i := 0; i < len(thresholds); i++ {
// 			isLast := (i == len(thresholds)-1)
// 			changed := false
//
// 			if i == 0 {
// 				if thresholds[i].TicketRange.Lower.Int != 0 ||
// 					thresholds[i].TicketRange.LowerType != pgtype.Inclusive {
// 					thresholds[i].TicketRange.Lower = pgtype.Int4{Int: 0, Status: pgtype.Present}
// 					thresholds[i].TicketRange.LowerType = pgtype.Inclusive
// 					changed = true
// 				}
// 			} else {
// 				prevUpper := thresholds[i-1].TicketRange.Upper
// 				if thresholds[i].TicketRange.Lower.Int != prevUpper.Int || thresholds[i].TicketRange.LowerType != pgtype.Inclusive {
// 					thresholds[i].TicketRange.Lower = prevUpper
// 					thresholds[i].TicketRange.LowerType = pgtype.Inclusive
// 					changed = true
// 				}
// 			}
//
// 			if isLast {
// 				if thresholds[i].TicketRange.UpperType != pgtype.Unbounded {
// 					thresholds[i].TicketRange.UpperType = pgtype.Unbounded
// 					changed = true
// 				}
// 			} else {
// 				if thresholds[i].TicketRange.UpperType == pgtype.Unbounded {
// 					nextLower := thresholds[i+1].TicketRange.Lower.Int
// 					if nextLower <= thresholds[i].TicketRange.Lower.Int {
// 						nextLower = thresholds[i].TicketRange.Lower.Int + 1
// 					}
// 					thresholds[i].TicketRange.Upper = pgtype.Int4{Int: nextLower, Status: pgtype.Present}
// 					thresholds[i].TicketRange.UpperType = pgtype.Exclusive
// 					changed = true
// 				} else if thresholds[i].TicketRange.UpperType != pgtype.Exclusive {
// 					thresholds[i].TicketRange.UpperType = pgtype.Exclusive
// 					changed = true
// 				}
// 			}
//
// 			if changed {
// 				if err := tx2.Save(&thresholds[i]).Error; err != nil {
// 					return err
// 				}
// 			}
// 		}
//
// 		return nil
// 	})
// 	if err != nil {
// 		return false, err
// 	}
//
// 	return true, nil
// }

func (s *ThresholdService) enforceChainIntegrity(
	tx *gorm.DB,
	typeOfTicketID uuid.UUID,
) error {
	var thresholds []models.Threshold
	if err := tx.Where("type_of_ticket_id = ?", typeOfTicketID).Order("lower(ticket_range) ASC NULLS FIRST").Find(&thresholds).Error; err != nil {
		return err
	}

	if len(thresholds) == 0 {
		return nil
	}

	for i := 0; i < len(thresholds); i++ {
		isFirst := (i == 0)
		isLast := (i == len(thresholds)-1)
		changed := false

		newSequence := i + 1
		if thresholds[i].Sequence != newSequence {
			thresholds[i].Sequence = newSequence
			changed = true
		}

		if isFirst {
			if thresholds[i].TicketRange.Lower.Int != 0 ||
				thresholds[i].TicketRange.LowerType != pgtype.Inclusive {
				thresholds[i].TicketRange.Lower = pgtype.Int4{Int: 0, Status: pgtype.Present}
				thresholds[i].TicketRange.LowerType = pgtype.Inclusive
				changed = true
			}
		} else {
			prevUpper := thresholds[i-1].TicketRange.Upper
			if thresholds[i].TicketRange.Lower.Int != prevUpper.Int {
				thresholds[i].TicketRange.Lower = prevUpper
				thresholds[i].TicketRange.LowerType = pgtype.Inclusive
				changed = true
			}
		}

		if isLast {
			if thresholds[i].TicketRange.UpperType != pgtype.Unbounded {
				thresholds[i].TicketRange.UpperType = pgtype.Unbounded
				changed = true
			}
		} else {
			nextLower := thresholds[i+1].TicketRange.Lower.Int
			if thresholds[i].TicketRange.Upper.Int != nextLower || thresholds[i].TicketRange.UpperType != pgtype.Exclusive {
				thresholds[i].TicketRange.Upper = pgtype.Int4{Int: nextLower, Status: pgtype.Present}
				thresholds[i].TicketRange.UpperType = pgtype.Exclusive
				changed = true
			}
		}

		if changed {
			if err := tx.Save(&thresholds[i]).Error; err != nil {
				return err
			}
		}
	}

	return nil
}

func (s *ThresholdService) GetByID(uid uuid.UUID) (*models.Threshold, error) {
	var ticket models.Threshold
	if err := s.db.First(&ticket, "id = ?", uid).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}

	return &ticket, nil
}

func (s *ThresholdService) CreateThreshold(
	createdThreshold models.Threshold,
	providedThresholds []models.Threshold,
) (*models.Threshold, error) {
	threshold := createdThreshold
	error := s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&threshold).Error; err != nil {
			return err
		}

		return s.enforceChainIntegrity(tx, threshold.TypeOfTicketId)
	})

	if error != nil {
		return nil, error
	}

	s.db.First(&threshold, "id = ?", threshold.ID)

	return &threshold, nil
}

func (s *ThresholdService) CreateMultipleThresholds(
	items []models.Threshold,
) ([]models.Threshold, error) {
	if len(items) == 0 {
		return nil, nil
	}

	if len(items) >= 2 {
		for i := 1; i < len(items); i++ {
			prev := items[i-1]
			if prev.TypeOfTicketId != items[i].TypeOfTicketId {
				return nil, errors.New("Type of Ticket for the Threshold needs to be the same")
			}
		}
	}

	err := s.db.Transaction(func(tx *gorm.DB) error {
		for i := range items {
			if err := tx.Create(&items[i]).Error; err != nil {
				return err
			}
		}
		// Calculate sequences and stitch bounds for the whole set

		return s.enforceChainIntegrity(tx, items[0].TypeOfTicketId)
	})
	if err != nil {
		return nil, err
	}

	// Refresh items from DB
	var updatedItems []models.Threshold
	s.db.Where("type_of_ticket_id = ?", items[0].TypeOfTicketId).
		Order("sequence ASC").
		Find(&updatedItems)
	return updatedItems, nil
}

func (s *ThresholdService) UpdateThreshold(
	id uuid.UUID,
	request request.ThresholdUpdateRequest,
) (*models.Threshold, error) {
	var updatedThreshold models.Threshold
	updates, err := utils.StructToMap(request)
	if err != nil {
		return nil, err
	}
	err = s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.First(&updatedThreshold, "id = ?", id).Error; err != nil {
			return err
		}

		if err := tx.Model(&models.Threshold{}).Updates(updates).Error; err != nil {
			return err
		}

		return s.enforceChainIntegrity(
			tx,
			updatedThreshold.TypeOfTicketId,
		)
	})
	if err != nil {
		return nil, err
	}

	s.db.First(&updatedThreshold, "id = ?", id)

	return &updatedThreshold, nil
}

func (s *ThresholdService) DeleteThreshold(id uuid.UUID) error {
	err := s.db.Transaction(func(tx *gorm.DB) error {
		result := tx.Where("id = ?", id).Delete(&models.Threshold{})
		if result.Error != nil {
			return result.Error
		}

		if result.RowsAffected == 0 {
			return errors.New("Threshold not found")
		}

		return nil
	})
	if err != nil {
		return err
	}

	return nil
}
