package models

import (
    "time"
    "github.com/google/uuid"
    "gorm.io/gorm"
)

type UserLocation struct {
    ID               uuid.UUID  `gorm:"type:uuid;primary_key" json:"id"`
    UserID           uuid.UUID  `gorm:"type:uuid;index;not null" json:"user_id"`
    Label            *string    `gorm:"type:varchar(50)" json:"label,omitempty"`
    AddressLine1     string     `gorm:"type:varchar(255);not null" json:"address_line_1"`
    AddressLine2     *string    `gorm:"type:varchar(255)" json:"address_line_2,omitempty"`
    Landmark         *string    `gorm:"type:varchar(255)" json:"landmark,omitempty"`
    Area             *string    `gorm:"type:varchar(100)" json:"area,omitempty"`
    City             string     `gorm:"type:varchar(100);not null" json:"city"`
    Region           string     `gorm:"type:varchar(100);not null" json:"region"`
    Latitude         float64    `json:"latitude"`
    Longitude        float64    `json:"longitude"`
    IsDefault        bool       `gorm:"default:false" json:"is_default"`
    DeliveryInstructions *string `gorm:"type:text" json:"delivery_instructions,omitempty"`
    CreatedAt        time.Time  `json:"created_at"`
    UpdatedAt        time.Time  `json:"updated_at"`

    User             User       `gorm:"foreignKey:UserID" json:"-"`
}

func (ul *UserLocation) BeforeCreate(tx *gorm.DB) error {
    if ul.ID == uuid.Nil {
        ul.ID = uuid.New()
    }
    return nil
}