package service

import (
	"errors"

	"github.com/rs/zerolog/log"
	"gorm.io/gorm"

	"backend/api/models"
)

// VolunteerService provides methods for interacting with the Volunteer model.
type SettingService struct {
	db *gorm.DB
}

// NewVolunteerService creates and returns a new instance of VolunteerService.
func NewSettingService(db *gorm.DB) *SettingService {
	return &SettingService{db: db}
}

func (s *SettingService) GetDescription() (string, error) {
	var result models.Settings
	if err := s.db.First(&result, "key = ?", models.GetSettingsDb().Description).Error; err != nil {
		log.Fatal().Err(err).Msg("Couldn't find key for Description")
		return "", errors.New("Couldn't find description")
	}

	return result.Value, nil
}
