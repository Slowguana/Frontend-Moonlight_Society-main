package service

import (
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"backend/api/models"
	"backend/api/utils"
)

// VolunteerService provides methods for interacting with the Volunteer model.
type VolunteerService struct {
	db *gorm.DB
}

// NewVolunteerService creates and returns a new instance of VolunteerService.
func NewVolunteerService(db *gorm.DB) *VolunteerService {
	return &VolunteerService{db: db}
}

func (s *VolunteerService) GetByUID(uid uuid.UUID) (any, error) {
	return s.GetVolunteerByGoogleCloudUID(uid)
}

func (s *VolunteerService) CreateTx(tx *gorm.DB, uid uuid.UUID) (any, error) {
	volunteer := &models.Volunteer{GoogleCloudUID: uid.String()}
	if err := tx.Create(volunteer).Error; err != nil {
		return nil, err
	}
	return volunteer, nil
}

func (s *VolunteerService) RoleName() string {
	return utils.FirebaseRoleVolunteer
}

// CreateVolunteer creates a new Volunteer record in the database.
func (s *VolunteerService) CreateVolunteer(googleCloudId uuid.UUID) (*models.Volunteer, error) {
	volunteer := &models.Volunteer{GoogleCloudUID: googleCloudId.String()}
	if err := s.db.Create(volunteer).Error; err != nil {
		return nil, err
	}
	return volunteer, nil
}

// GetVolunteerByGoogleCloudUID retrieves a single Volunteer record by its GoogleCloudUID.
func (s *VolunteerService) GetVolunteerByGoogleCloudUID(
	googleCloudId uuid.UUID,
) (*models.Volunteer, error) {
	var volunteer models.Volunteer
	if err := s.db.First(&volunteer, "google_cloud_uid = ?", googleCloudId).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil // Return nil if the record is not found
		}
		return nil, err
	}
	return &volunteer, nil
}
