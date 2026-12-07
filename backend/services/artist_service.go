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
type ArtistService struct {
	db *gorm.DB
}

// NewVolunteerService creates and returns a new instance of VolunteerService.
func NewArtistService(db *gorm.DB) *ArtistService {
	return &ArtistService{db: db}
}

func (s *ArtistService) GetAll() ([]models.Artist, error) {
	var artists []models.Artist
	if err := s.db.Find(&artists).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}

	return artists, nil
}

func (s *ArtistService) GetPaginated(page, pageSize int) ([]models.Artist, error) {
	var artists []models.Artist
	if err := s.db.Limit(pageSize).Offset(page).Find(&artists).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}

	return artists, nil
}

func (s *ArtistService) GetByID(uid uuid.UUID) (*models.Artist, error) {
	var artist models.Artist
	if err := s.db.First(&artist, "id = ?", uid).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}

	return &artist, nil
}

func (s *ArtistService) GetArtistsByEvent(eventID uuid.UUID) (*[]models.Artist, error) {
	var artists []models.Artist

	if err := postgresutils.GetArtistsByEvent(s.db, &artists, eventID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}

	return &artists, nil
}

func (s *ArtistService) CreateArtistLinkToEvent(
	artistID uuid.UUID,
	eventID uuid.UUID,
) (*models.ArtistEvent, error) {
	artist_event := models.ArtistEvent{ArtistId: artistID, EventId: eventID}
	error := s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&artist_event).Error; err != nil {
			return err
		}
		return nil
	})

	if error != nil {
		return nil, error
	}

	return &artist_event, nil
}

func (s *ArtistService) DeleteArtistLinkToEvent(id uuid.UUID) error {
	err := s.db.Transaction(func(tx *gorm.DB) error {
		result := tx.Where("id = ?", id).Delete(&models.ArtistEvent{})
		if result.Error != nil {
			return result.Error
		}

		if result.RowsAffected == 0 {
			return errors.New("Artist not found")
		}

		return nil
	})
	if err != nil {
		return err
	}

	return nil
}

func (s *ArtistService) CreateArtist(createdArtist models.Artist) (*models.Artist, error) {
	artist := createdArtist
	error := s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&artist).Error; err != nil {
			return err
		}
		return nil
	})

	if error != nil {
		return nil, error
	}

	return &artist, nil
}

func (s *ArtistService) UpdateArtist(
	id uuid.UUID,
	request request.ArtistUpdateRequest,
) (*models.Artist, error) {
	var updatedArtist models.Artist
	updates, err := utils.StructToMap(request)
	if err != nil {
		return nil, err
	}
	err = s.db.Transaction(func(tx *gorm.DB) error {
		result := tx.Model(&models.Artist{}).Where("id = ?", id).Updates(updates)

		if result.Error != nil {
			return result.Error
		}

		if result.RowsAffected == 0 {
			return errors.New("No updates made")
		}

		if err := tx.First(&updatedArtist, "id = ?", id).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return errors.New("Updated artist not found")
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

func (s *ArtistService) DeleteArtist(id uuid.UUID) error {
	err := s.db.Transaction(func(tx *gorm.DB) error {
		result := tx.Where("id = ?", id).Delete(&models.Artist{})
		if result.Error != nil {
			return result.Error
		}

		if result.RowsAffected == 0 {
			return errors.New("Artist not found")
		}

		return nil
	})
	if err != nil {
		return err
	}

	return nil
}
