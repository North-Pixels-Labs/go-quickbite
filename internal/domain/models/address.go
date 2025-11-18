package models

import (
    "time"
    "github.com/google/uuid"
    "gorm.io/gorm"
)

type Address struct {
    ID               uuid.UUID      `gorm:"type:uuid;primary_key" json:"id"`
    UserID           *uuid.UUID     `gorm:"type:uuid;index" json:"user_id,omitempty"`
    Label            *string        `gorm:"type:varchar(50)" json:"label,omitempty"`
    StreetAddress    string         `gorm:"type:varchar(255);not null" json:"street_address"`
    Apartment        *string        `gorm:"type:varchar(50)" json:"apartment,omitempty"`
    City             string         `gorm:"type:varchar(100);not null" json:"city"`
    State            string         `gorm:"type:varchar(100);not null" json:"state"`
    PostalCode       string         `gorm:"type:varchar(20);not null" json:"postal_code"`
    Country          string         `gorm:"type:varchar(100);not null" json:"country"`
    Latitude         *float64       `json:"latitude,omitempty"`
    Longitude        *float64       `json:"longitude,omitempty"`
    DeliveryInstructions *string    `gorm:"type:text" json:"delivery_instructions,omitempty"`
    IsDefault        bool           `gorm:"default:false" json:"is_default"`
    CreatedAt        time.Time      `json:"created_at"`
    UpdatedAt        time.Time      `json:"updated_at"`

    User             *User          `gorm:"foreignKey:UserID" json:"-"`
}

func (a *Address) BeforeCreate(tx *gorm.DB) error {
    if a.ID == uuid.Nil {
        a.ID = uuid.New()
    }
    return nil
}