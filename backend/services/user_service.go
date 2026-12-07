package service

import (
	"github.com/google/uuid"
	"github.com/rs/zerolog/log"
	"gorm.io/gorm"

	"backend/api/models"
	"backend/api/utils"
)

// UserClientService provides methods for interacting with the UserClient model.
type UserClientService struct {
	db *gorm.DB
}

// NewUserClientService creates and returns a new instance of UserClientService.
func NewUserClientService(db *gorm.DB) *UserClientService {
	return &UserClientService{db: db}
}

func (s *UserClientService) GetByUID(uid uuid.UUID) (any, error) {
	result, err := s.GetUserClientByGoogleCloudUID(uid)
	if err != nil {
		return nil, err
	}

	if result == nil {
		return nil, nil
	}

	return result, nil
}

func (s *UserClientService) CreateTx(tx *gorm.DB, uid uuid.UUID) (any, error) {
	user := &models.UserClient{GoogleCloudUID: uid.String()}
	log.Debug().Msg("Trying to create user client on internal db")
	if err := tx.Create(user).Error; err != nil {
		return nil, err
	}
	return user, nil
}

func (s *UserClientService) RoleName() string {
	return utils.FirebaseRoleUserClient
}

// CreateUserClient creates a new UserClient record in the database.
func (s *UserClientService) CreateUserClient(googleCloudId uuid.UUID) (*models.UserClient, error) {
	client := &models.UserClient{
		GoogleCloudUID: googleCloudId.String(),
		NumberOfPoints: 0, // Initialize points
	}
	if err := s.db.Create(client).Error; err != nil {
		return nil, err
	}
	return client, nil
}

// GetUserClientByGoogleCloudUID retrieves a single UserClient record by its GoogleCloudUID.
func (s *UserClientService) GetUserClientByGoogleCloudUID(
	googleCloudId uuid.UUID,
) (*models.UserClient, error) {
	var client models.UserClient
	if err := s.db.First(&client, "google_cloud_uid = ?", googleCloudId).Error; err != nil {
		log.Debug().Err(err).Msg("Error happened on retrieval of user client")
		if err == gorm.ErrRecordNotFound {
			log.Debug().Msg("Returning not found user client")
			return nil, nil // Return nil if the record is not found
		}
		return nil, err
	}
	return &client, nil
}
