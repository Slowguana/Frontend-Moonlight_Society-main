package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type TicketReservation struct {
	ID             uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	CreatedAt      time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt      time.Time `gorm:"autoUpdateTime" json:"updated_at"`
	EventId        uuid.UUID `gorm:"type:uuid;not null" json:"event_id"`
	TypeOfTicketId uuid.UUID `gorm:"type:uuid;not null" json:"type_of_ticket_id"` 
	UserId         uuid.UUID `gorm:"type:uuid;not null" json:"user_id"`
	ExpiresAt      time.Time `gorm:"not null" json:"expires_at"`
}

func (c *TicketReservation) BeforeCreate(tx *gorm.DB) (err error) {
	c.ID = uuid.New()
	return err
}
