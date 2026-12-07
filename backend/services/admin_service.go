package service

import (
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"backend/api/models"
	"backend/api/utils"
)

// AdminService provides methods for interacting with the Admin model.
type AdminService struct {
	db *gorm.DB
}

// NewAdminService creates and returns a new instance of AdminService.
func NewAdminService(db *gorm.DB) *AdminService {
	return &AdminService{db: db}
}

func (s *AdminService) GetByUID(uid uuid.UUID) (any, error) {
	return s.GetAdminByGoogleCloudUID(uid)
}

func (s *AdminService) CreateTx(tx *gorm.DB, uid uuid.UUID) (any, error) {
	admin := &models.Admin{GoogleCloudUID: uid.String()}
	if err := tx.Create(admin).Error; err != nil {
		return nil, err
	}
	return admin, nil
}

func (s *AdminService) RoleName() string {
	return utils.FirebaseRoleAdmin
}

// CreateAdmin creates a new Admin record in the database.
func (s *AdminService) CreateAdmin(googleCloudId string) (*models.Admin, error) {
	admin := &models.Admin{GoogleCloudUID: googleCloudId}
	if err := s.db.Create(admin).Error; err != nil {
		return nil, err
	}
	return admin, nil
}

// GetAdminByID retrieves a single Admin record by its ID.
func (s *AdminService) GetAdminByID(id uuid.UUID) (*models.Admin, error) {
	var admin models.Admin
	if err := s.db.First(&admin, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil // Return nil if the record is not found
		}
		return nil, err
	}
	return &admin, nil
}

func (s *AdminService) GetAdminByGoogleCloudUID(googleCloudId uuid.UUID) (*models.Admin, error) {
	var admin models.Admin
	if err := s.db.First(&admin, "google_cloud_uid = ?", googleCloudId).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil // Return nil if the record is not found
		}
		return nil, err
	}
	return &admin, nil
}

// GetAllAdmins retrieves all Admin records from the database.
func (s *AdminService) GetAllAdmins() ([]models.Admin, error) {
	var admins []models.Admin
	if err := s.db.Find(&admins).Error; err != nil {
		return nil, err
	}
	return admins, nil
}

// DeleteAdmin deletes an Admin record by its ID.
func (s *AdminService) DeleteAdmin(id uuid.UUID) error {
	result := s.db.Delete(&models.Admin{}, "id = ?", id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return errors.New("Admin record not found.")
	}
	return nil
}
