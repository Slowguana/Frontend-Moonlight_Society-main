package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Artist struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	CreatedAt   time.Time `gorm:"autoCreateTime"                                 json:"created_at"`
	UpdatedAt   time.Time `gorm:"autoUpdateTime"                                 json:"updated_at"`
	Name        string    `                                                      json:"name"`
	ArtistImage string    `                                                      json:"artist_image"`
}

func (c *Artist) BeforeCreate(tx *gorm.DB) (err error) {
	c.ID = uuid.New()
	return
}
