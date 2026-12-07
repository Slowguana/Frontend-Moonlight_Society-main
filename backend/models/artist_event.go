package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ArtistEvent struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	CreatedAt time.Time `gorm:"autoCreateTime"                                 json:"created_at"`
	UpdatedAt time.Time `gorm:"autoUpdateTime"                                 json:"updated_at"`
	EventId   uuid.UUID `gorm:"type:uuid"                                      json:"event_id"`
	ArtistId  uuid.UUID `gorm:"type:uuid"                                      json:"artist_id"`

	Event  Event  `json:"event"`
	Artist Artist `json:"artist"`
}

func (c *ArtistEvent) BeforeCreate(tx *gorm.DB) (err error) {
	c.ID = uuid.New()
	return
}
