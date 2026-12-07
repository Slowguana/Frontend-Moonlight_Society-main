package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Settings struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	CreatedAt time.Time `gorm:"autoCreateTime"                                 json:"created_at"`
	UpdatedAt time.Time `gorm:"autoUpdateTime"                                 json:"updated_at"`
	Key       string    `                                                      json:"key"`
	Value     string    `                                                      json:"value"`
}

func (c *Settings) BeforeCreate(tx *gorm.DB) (err error) {
	c.ID = uuid.New()
	return err
}

type SettingsKeys struct {
	Description string
}

func GetSettingsDb() SettingsKeys {
	return SettingsKeys{
		Description: "description",
	}
}
