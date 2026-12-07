package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Volunteer struct {
	ID             uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	CreatedAt      time.Time `gorm:"autoCreateTime"                                 json:"created_at"`
	UpdatedAt      time.Time `gorm:"autoUpdateTime"                                 json:"updated_at"`
	GoogleCloudUID string    `gorm:"uniqueIndex;not null"                           json:"google_cloud_uid"`
}

func (c *Volunteer) BeforeCreate(tx *gorm.DB) (err error) {
	c.ID = uuid.New()
	return
}
