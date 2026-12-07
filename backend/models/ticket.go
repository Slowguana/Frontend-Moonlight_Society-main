package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Ticket struct {
	ID             uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	CreatedAt      time.Time `gorm:"autoCreateTime"                                 json:"created_at"`
	UpdatedAt      time.Time `gorm:"autoUpdateTime"                                 json:"updated_at"`
	TypeOfTicketId uuid.UUID `gorm:"type:uuid;not null;index:idx_ticket_type_id"    json:"type_of_ticket_id"`
	CommandId      uuid.UUID `gorm:"type:uuid;not null"                             json:"command_id"`
	Secret         string    `gorm:"uniqueIndex;not null"                           json:"secret"`

	TypeOfTicket TypeOfTicket `json:"type_of_ticket"`
	Command      Command      `json:"command"`
}

func (c *Ticket) BeforeCreate(tx *gorm.DB) (err error) {
	c.ID = uuid.New()
	return err
}
