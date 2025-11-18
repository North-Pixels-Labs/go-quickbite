package models

import (
    "time"
    "github.com/google/uuid"
    "gorm.io/gorm"
)

type Notification struct {
    ID        uuid.UUID `gorm:"type:uuid;primary_key" json:"id"`
    UserID    uuid.UUID `gorm:"type:uuid;index;not null" json:"user_id"`
    Type      string    `gorm:"type:varchar(30);not null" json:"type"`
    Title     string    `gorm:"type:varchar(200);not null" json:"title"`
    Message   string    `gorm:"type:text;not null" json:"message"`
    Data      *string   `gorm:"type:jsonb" json:"data,omitempty"`
    IsRead    bool      `gorm:"default:false" json:"is_read"`
    ReadAt    *time.Time `json:"read_at,omitempty"`
    CreatedAt time.Time `json:"created_at"`

    User      User      `gorm:"foreignKey:UserID" json:"-"`
}

func (n *Notification) BeforeCreate(tx *gorm.DB) error {
    if n.ID == uuid.Nil {
        n.ID = uuid.New()
    }
    return nil
}