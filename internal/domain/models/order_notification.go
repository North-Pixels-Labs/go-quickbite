package models

import (
    "time"
    "github.com/google/uuid"
    "gorm.io/gorm"
)

type OrderNotification struct {
    ID             uuid.UUID `gorm:"type:uuid;primary_key" json:"id"`
    OrderID        uuid.UUID `gorm:"type:uuid;index;not null" json:"order_id"`
    RecipientID    uuid.UUID `gorm:"type:uuid;index;not null" json:"recipient_id"`
    RecipientType  string    `gorm:"type:varchar(20);not null" json:"recipient_type"`
    NotificationType string  `gorm:"type:varchar(30);not null" json:"notification_type"`
    Channel        string    `gorm:"type:varchar(20);not null" json:"channel"`
    Status         string    `gorm:"type:varchar(20);not null" json:"status"`
    Message        string    `gorm:"type:text;not null" json:"message"`
    SentAt         *time.Time `json:"sent_at,omitempty"`
    DeliveredAt    *time.Time `json:"delivered_at,omitempty"`
    CreatedAt      time.Time `json:"created_at"`

    Order          Order     `gorm:"foreignKey:OrderID" json:"-"`
    Recipient      User      `gorm:"foreignKey:RecipientID" json:"-"`
}

func (on *OrderNotification) BeforeCreate(tx *gorm.DB) error {
    if on.ID == uuid.Nil {
        on.ID = uuid.New()
    }
    return nil
}