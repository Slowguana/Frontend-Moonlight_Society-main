package service

import (
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"backend/api/models"
	"backend/api/models/request"
	"backend/api/utils"
)

// VolunteerService provides methods for interacting with the Volunteer model.
type EventService struct {
	db *gorm.DB
}

// NewVolunteerService creates and returns a new instance of VolunteerService.
func NewEventService(db *gorm.DB) *EventService {
	return &EventService{db: db}
}

func (s *EventService) GetAll() ([]models.Event, error) {
	var events []models.Event
	if err := s.db.Find(&events).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}

	return events, nil
}

func (s *EventService) GetPaginated(page, pageSize int) ([]models.Event, error) {
	var events []models.Event
	if err := s.db.Order("time_of_event desc").Limit(pageSize).Offset(page).Find(&events).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}

	return events, nil
}

func (s *EventService) GetByID(uid uuid.UUID) (*models.Event, error) {
	var event models.Event
	if err := s.db.First(&event, "id = ?", uid).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}

	return &event, nil
}

func (s *EventService) CreateEvent(createdEvent models.Event) (*models.Event, error) {
	event := createdEvent
	error := s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&event).Error; err != nil {
			return err
		}
		return nil
	})

	if error != nil {
		return nil, error
	}

	return &event, nil
}

func (s *EventService) UpdateEvent(
	id uuid.UUID,
	request request.EventUpdateRequest,
) (*models.Event, error) {
	var updatedEvent models.Event
	updates, err := utils.StructToMap(request)
	if err != nil {
		return nil, err
	}
	err = s.db.Transaction(func(tx *gorm.DB) error {
		result := tx.Model(&models.Event{}).Where("id = ?", id).Updates(updates)

		if result.Error != nil {
			return result.Error
		}

		if result.RowsAffected == 0 {
			return errors.New("No updates made")
		}

		if err := tx.First(&updatedEvent, "id = ?", id).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return errors.New("Updated event not found")
			}
			return err
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return &updatedEvent, nil
}

func (s *EventService) DeleteEvent(id uuid.UUID) error {
	err := s.db.Transaction(func(tx *gorm.DB) error {
		result := tx.Where("id = ?", id).Delete(&models.Event{})
		if result.Error != nil {
			return result.Error
		}

		if result.RowsAffected == 0 {
			return errors.New("Event not found")
		}

		return nil
	})
	if err != nil {
		return err
	}

	return nil
}
