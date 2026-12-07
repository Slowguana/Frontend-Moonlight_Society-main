package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type TypeOfTicket struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	CreatedAt time.Time `gorm:"autoCreateTime"                                 json:"created_at"`
	UpdatedAt time.Time `gorm:"autoUpdateTime"                                 json:"updated_at"`
	Name      string    `                                                      json:"name"`
	EventId   uuid.UUID `gorm:"type:uuid;not null;index:idx_type_event_id"     json:"event_id"`

	TicketsSoldCount     int       `gorm:"default:0;not null" json:"-"`
	TicketsReservedCount int       `gorm:"default:0;not null" json:"-"`
	CurrentThresholdId   uuid.UUID `gorm:"type:uuid"          json:"-"`

	Event *Event `json:"-"`
}

func (c *TypeOfTicket) BeforeCreate(tx *gorm.DB) (err error) {
	// Set the ID
	c.ID = uuid.New()

	return err
}
