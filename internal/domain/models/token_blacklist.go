package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type TokenBlacklist struct {
	ID        uuid.UUID `gorm:"type:uuid;primary_key" json:"id"`
	TokenHash string    `gorm:"type:varchar(64);not null;uniqueIndex" json:"-"` // SHA-256 hash of token
	UserID    uuid.UUID `gorm:"type:uuid;not null;index" json:"user_id"`
	ExpiresAt time.Time `gorm:"not null" json:"expires_at"`
	Reason    string    `gorm:"type:varchar(100)" json:"reason"` // logout, password_change, security
	CreatedAt time.Time `json:"created_at"`

	// Relationships
	User User `gorm:"foreignKey:UserID" json:"-"`
}

func (tb *TokenBlacklist) BeforeCreate(tx *gorm.DB) error {
	if tb.ID == uuid.Nil {
		tb.ID = uuid.New()
	}
	return nil
}

func (tb *TokenBlacklist) IsExpired() bool {
	return time.Now().After(tb.ExpiresAt)
}
