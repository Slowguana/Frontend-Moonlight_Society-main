package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Event struct {
	ID          uuid.UUID      `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	CreatedAt   time.Time      `gorm:"autoCreateTime"                                 json:"created_at"`
	UpdatedAt   time.Time      `gorm:"autoUpdateTime"                                 json:"updated_at"`
	Name        string         `                                                      json:"name"`
	TimeOfEvent time.Time      `                                                      json:"time_of_event"`
	Location    string         `                                                      json:"location"`
	Description string         `                                                      json:"description"`
	Banner      string         `                                                      json:"banner"`
	Regulation  string         `                                                      json:"regulation"`
}

func (c *Event) BeforeCreate(tx *gorm.DB) (err error) {
	c.ID = uuid.New()
	return err
}
