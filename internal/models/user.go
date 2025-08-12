package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type User struct {
	ID               uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	PhoneNumber      string    `gorm:"unique;not null" json:"phone_number"`
	Name             string    `gorm:"size:100" json:"name,omitempty"`
	RegistrationDate time.Time `gorm:"autoCreateTime" json:"registration_date"`
}

func (u *User) BeforeCreate(tx *gorm.DB) (err error) {
	u.ID = uuid.New()
	return
}
