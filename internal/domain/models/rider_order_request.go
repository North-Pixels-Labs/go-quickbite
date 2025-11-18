package models

import (
    "time"
    "github.com/google/uuid"
    "gorm.io/gorm"
)

type RiderOrderRequest struct {
    ID        uuid.UUID `gorm:"type:uuid;primary_key" json:"id"`
    OrderID   uuid.UUID `gorm:"type:uuid;index;not null" json:"order_id"`
    RiderID   uuid.UUID `gorm:"type:uuid;index;not null" json:"rider_id"`
    Status    string    `gorm:"type:varchar(20);not null" json:"status"`
    SentAt    time.Time `json:"sent_at"`
    RespondedAt *time.Time `json:"responded_at,omitempty"`
    ExpiresAt time.Time `json:"expires_at"`
    CreatedAt time.Time `json:"created_at"`

    Order     Order     `gorm:"foreignKey:OrderID" json:"-"`
    Rider     Rider     `gorm:"foreignKey:RiderID" json:"-"`
}

func (ror *RiderOrderRequest) BeforeCreate(tx *gorm.DB) error {
    if ror.ID == uuid.Nil {
        ror.ID = uuid.New()
    }
    return nil
}