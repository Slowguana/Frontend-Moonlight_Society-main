package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Command struct {
	ID                 uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	CreatedAt          time.Time  `gorm:"autoCreateTime"                                 json:"created_at"`
	UpdatedAt          time.Time  `gorm:"autoUpdateTime"                                 json:"updated_at"`
	UserId             *uuid.UUID `gorm:"type:uuid"                                      json:"user_id"`
	Email              string     `                                                      json:"email"`
	CommandDate        time.Time  `                                                      json:"command_date"`
	TotalAmountInCents int64      `gorm:"type:money"                                     json:"total_amount_in_cents"`
	InvoiceId          string     `                                                      json:"invoice_id"`
	InvoicePdfUrl      string     `                                                      json:"invoice_pdf_url"`

	User UserClient `json:"user"`
}

func (c *Command) BeforeCreate(tx *gorm.DB) (err error) {
	c.ID = uuid.New()
	return
}
