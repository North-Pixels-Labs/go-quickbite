package models

import (
    "time"
    "github.com/google/uuid"
    "gorm.io/gorm"
)

type OrderStatusHistory struct {
    ID        uuid.UUID `gorm:"type:uuid;primary_key" json:"id"`
    OrderID   uuid.UUID `gorm:"type:uuid;index;not null" json:"order_id"`
    Status    string    `gorm:"type:varchar(30);not null" json:"status"`
    Notes     *string   `gorm:"type:text" json:"notes,omitempty"`
    UpdatedBy *uuid.UUID `gorm:"type:uuid" json:"updated_by,omitempty"`
    CreatedAt time.Time `json:"created_at"`

    Order     Order     `gorm:"foreignKey:OrderID" json:"-"`
}

func (osh *OrderStatusHistory) BeforeCreate(tx *gorm.DB) error {
    if osh.ID == uuid.Nil {
        osh.ID = uuid.New()
    }
    return nil
}