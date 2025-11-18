package models

import (
    "time"
    "github.com/google/uuid"
    "gorm.io/gorm"
)

type SuperAdminAction struct {
    ID         uuid.UUID `gorm:"type:uuid;primary_key" json:"id"`
    AdminID    uuid.UUID `gorm:"type:uuid;index;not null" json:"admin_id"`
    ActionType string    `gorm:"type:varchar(50);not null" json:"action_type"`
    TargetType string    `gorm:"type:varchar(20);not null" json:"target_type"`
    TargetID   *uuid.UUID `gorm:"type:uuid" json:"target_id,omitempty"`
    Details    *string   `gorm:"type:jsonb" json:"details,omitempty"`
    IPAddress  *string   `gorm:"type:varchar(45)" json:"ip_address,omitempty"`
    UserAgent  *string   `gorm:"type:varchar(255)" json:"user_agent,omitempty"`
    CreatedAt  time.Time `json:"created_at"`

    Admin      User      `gorm:"foreignKey:AdminID" json:"-"`
}

func (sa *SuperAdminAction) BeforeCreate(tx *gorm.DB) error {
    if sa.ID == uuid.Nil {
        sa.ID = uuid.New()
    }
    return nil
}