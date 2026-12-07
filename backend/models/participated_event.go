package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ParticipatedEvents struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	CreatedAt time.Time `gorm:"autoCreateTime"                                 json:"created_at"`
	UpdatedAt time.Time `gorm:"autoUpdateTime"                                 json:"updated_at"`
	UserId    uuid.UUID `gorm:"type:uuid"                                      json:"user_id"`
	EventId   uuid.UUID `gorm:"type:uuid"                                      json:"event_id"`

	User  UserClient `json:"user"`
	Event Event      `json:"event"`
}

func (c *ParticipatedEvents) BeforeCreate(tx *gorm.DB) (err error) {
	c.ID = uuid.New()
	return
}
