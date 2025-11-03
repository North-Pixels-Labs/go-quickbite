package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type EmailVerification struct {
	ID         uuid.UUID  `gorm:"type:uuid;primary_key" json:"id"`
	Email      string     `gorm:"not null;index" json:"email"`
	OTPCode    string     `gorm:"not null" json:"-"`
	ExpiresAt  time.Time  `gorm:"not null" json:"expires_at"`
	VerifiedAt *time.Time `json:"verified_at,omitempty"`
	Attempts   int        `gorm:"default:0" json:"attempts"`
	CreatedAt  time.Time  `json:"created_at"`
}

func (ev *EmailVerification) BeforeCreate(tx *gorm.DB) error {
	if ev.ID == uuid.Nil {
		ev.ID = uuid.New()
	}
	return nil
}

func (ev *EmailVerification) IsExpired() bool {
	return time.Now().After(ev.ExpiresAt)
}

func (ev *EmailVerification) IsVerified() bool {
	return ev.VerifiedAt != nil
}

type PhoneVerification struct {
	ID         uuid.UUID  `gorm:"type:uuid;primary_key" json:"id"`
	Phone      string     `gorm:"not null;index" json:"phone"`
	OTPCode    string     `gorm:"not null" json:"-"`
	ExpiresAt  time.Time  `gorm:"not null" json:"expires_at"`
	VerifiedAt *time.Time `json:"verified_at,omitempty"`
	Attempts   int        `gorm:"default:0" json:"attempts"`
	CreatedAt  time.Time  `json:"created_at"`
}

func (pv *PhoneVerification) BeforeCreate(tx *gorm.DB) error {
	if pv.ID == uuid.Nil {
		pv.ID = uuid.New()
	}
	return nil
}

func (pv *PhoneVerification) IsExpired() bool {
	return time.Now().After(pv.ExpiresAt)
}

func (pv *PhoneVerification) IsVerified() bool {
	return pv.VerifiedAt != nil
}
