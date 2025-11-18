package models

import (
    "time"
    "github.com/google/uuid"
    "gorm.io/gorm"
)

type DeliveryConfirmation struct {
    ID              uuid.UUID `gorm:"type:uuid;primary_key" json:"id"`
    OrderID         uuid.UUID `gorm:"type:uuid;index;not null" json:"order_id"`
    RiderID         uuid.UUID `gorm:"type:uuid;index;not null" json:"rider_id"`
    ConfirmationMethod string `gorm:"type:varchar(20);not null" json:"confirmation_method"`
    CodeEntered      *string   `gorm:"type:varchar(10)" json:"code_entered,omitempty"`
    IsSuccessful     bool      `gorm:"not null" json:"is_successful"`
    AttemptCount     int       `gorm:"default:1" json:"attempt_count"`
    ConfirmedAt      *time.Time `json:"confirmed_at,omitempty"`
    CreatedAt        time.Time `json:"created_at"`

    Order            Order     `gorm:"foreignKey:OrderID" json:"-"`
    Rider            Rider     `gorm:"foreignKey:RiderID" json:"-"`
}

func (dc *DeliveryConfirmation) BeforeCreate(tx *gorm.DB) error {
    if dc.ID == uuid.Nil {
        dc.ID = uuid.New()
    }
    return nil
}