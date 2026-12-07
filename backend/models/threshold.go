package models

import (
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgtype"
	"gorm.io/gorm"
)

type Threshold struct {
	ID             uuid.UUID        `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	CreatedAt      time.Time        `gorm:"autoCreateTime"                                 json:"created_at"`
	UpdatedAt      time.Time        `gorm:"autoUpdateTime"                                 json:"updated_at"`
	TypeOfTicketId uuid.UUID        `gorm:"type:uuid;not null"                             json:"-"`
	TicketRange    pgtype.Int4range `gorm:"type:int4range;not null"                        json:"ticket_range"`
	PriceInCents   int64            `gorm:"not null"                                       json:"price_in_cents"`
	Sequence       int              `gorm:"not null"                                       json:"-"`
}

func (c *Threshold) BeforeCreate(tx *gorm.DB) (err error) {
	c.ID = uuid.New()
	return err
}
