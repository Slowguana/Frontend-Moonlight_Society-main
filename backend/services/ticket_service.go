package service

import (
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"

	postgresutils "backend/api/database/postgres_utils"
	"backend/api/models"
	"backend/api/models/request"
	"backend/api/utils"
)

// VolunteerService provides methods for interacting with the Volunteer model.
type TicketService struct {
	db *gorm.DB
}

// NewVolunteerService creates and returns a new instance of VolunteerService.
func NewTicketService(db *gorm.DB) *TicketService {
	return &TicketService{db: db}
}

func (s *TicketService) GetByID(uid uuid.UUID) (*models.Ticket, error) {
	var ticket models.Ticket
	if err := s.db.First(&ticket, "id = ?", uid).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}

	return &ticket, nil
}

func (s *TicketService) GetAllTypeOfTickets() ([]models.TypeOfTicket, error) {
	var ticket []models.TypeOfTicket
	if err := s.db.Find(&ticket).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}

		return nil, err
	}

	return ticket, nil
}

func (s *TicketService) GetTypeOfTicketById(uid uuid.UUID) (*models.TypeOfTicket, error) {
	var ticket models.TypeOfTicket
	if err := s.db.Find(&ticket, "id = ?", uid).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}

	return &ticket, nil
}

func (s *TicketService) CreateTypeOfTicket(
	createdTypeOfTicket models.TypeOfTicket,
	providedThresholds []models.Threshold,
) (*models.TypeOfTicket, error) {
	typeOfTicket := createdTypeOfTicket

	error := s.db.Transaction(func(tx *gorm.DB) error {
		thresholdService := NewThresholdService(tx)
		if err := tx.Create(&typeOfTicket).Error; err != nil {
			return err
		}

		var finalThresholds []models.Threshold
		if len(providedThresholds) == 0 {
			return errors.New("Threshold not provided")
		}

		for i := range providedThresholds {
			providedThresholds[i].TypeOfTicketId = typeOfTicket.ID
		}
		finalThresholds = providedThresholds

		_, err := thresholdService.CreateMultipleThresholds(finalThresholds)
		if err != nil {
			return err
		}

		var firstThreshold models.Threshold
		if err := tx.Where("type_of_ticket_id = ? AND sequence = 1", typeOfTicket.ID).First(&firstThreshold).Error; err != nil {
			return err
		}

		if err := tx.Model(&typeOfTicket).Update("CurrentThresholdId", firstThreshold.ID).Error; err != nil {
			return err
		}

		return nil
	})

	if error != nil {
		return nil, error
	}

	return &typeOfTicket, nil
}

func (s *TicketService) UpdateTypeOfTicket(
	id uuid.UUID,
	request request.TypeOfTicketUpdateRequest,
) (*models.TypeOfTicket, error) {
	var updatedArtist models.TypeOfTicket
	updates, err := utils.StructToMap(request)
	if err != nil {
		return nil, err
	}
	err = s.db.Transaction(func(tx *gorm.DB) error {
		result := tx.Model(&models.TypeOfTicket{}).Where("id = ?", id).Updates(updates)

		if result.Error != nil {
			return result.Error
		}

		if result.RowsAffected == 0 {
			return errors.New("No updates made")
		}

		if err := tx.First(&updatedArtist, "id = ?", id).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return errors.New("Updated type of ticket not found")
			}
			return err
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return &updatedArtist, nil
}

func (s *TicketService) DeleteTypeOfTicket(id uuid.UUID) error {
	err := s.db.Transaction(func(tx *gorm.DB) error {
		result := tx.Where("id = ?", id).Delete(&models.TypeOfTicket{})
		if result.Error != nil {
			return result.Error
		}

		if result.RowsAffected == 0 {
			return errors.New("TypeOfTicket not found")
		}

		return nil
	})
	if err != nil {
		return err
	}

	return nil
}

func (s *TicketService) ReserveTicket(
	typeOfTicket uuid.UUID,
	userId uuid.UUID,
	quantity int,
) (*[]request.ReservationResult, error) {
	var reservations *[]request.ReservationResult
	err := s.db.Transaction(func(tx *gorm.DB) error {
		result, err := postgresutils.ReserveTickets(tx, typeOfTicket, userId, quantity)
		if err != nil {
			return err
		}

		reservations = &result
		return nil
	})
	if err != nil {
		return nil, err
	}

	return reservations, nil
}

func (s *TicketService) DeleteTicketReservation(id uuid.UUID) error {
	err := s.db.Transaction(func(tx *gorm.DB) error {
		result := tx.Where("id = ?", id).Delete(&models.TicketReservation{})
		if result.Error != nil {
			return result.Error
		}

		if result.RowsAffected == 0 {
			return errors.New("TicketReservation not found")
		}

		return nil
	})
	if err != nil {
		return err
	}

	return nil
}

func (s *TicketService) DeleteAllTicketReservationsForUser(user_id uuid.UUID) error {
	err := s.db.Transaction(func(tx *gorm.DB) error {
		result := tx.Where("user_id = ?", user_id).Delete(models.TicketReservation{})
		if result.Error != nil {
			return result.Error
		}

		if result.RowsAffected == 0 {
			return errors.New("TicketReservations not found")
		}

		return nil
	})
	if err != nil {
		return err
	}

	return nil
}

func (s *TicketService) GetAllTicketsByEvent(event_id uuid.UUID) ([]models.Ticket, error) {
	var result []models.Ticket

	err := s.db.Model(&models.Ticket{}).
		Joins("JOIN type_of_tickets ON type_of_tickets.id = tickets.type_of_ticket_id").
		Where("type_of_tickets.event_id = ?", event_id).
		Find(&result)
	if errors.Is(err.Error, gorm.ErrRecordNotFound) {
		return []models.Ticket{}, nil
	}

	if err.Error != nil {
		return nil, err.Error
	}

	return result, nil
}

func (s *TicketService) GetAllTypeOfTicketsByEvent(
	event_id uuid.UUID,
) ([]models.TypeOfTicket, error) {
	var result []models.TypeOfTicket

	err := s.db.Model(&models.TypeOfTicket{}).
		Find(&result, "event_id = ?", event_id)
	if errors.Is(err.Error, gorm.ErrRecordNotFound) {
		return []models.TypeOfTicket{}, nil
	}

	if err.Error != nil {
		return nil, err.Error
	}

	return result, nil
}
