package models

import (
    "time"
    "github.com/google/uuid"
    "gorm.io/gorm"
)

type Restaurant struct {
    ID                    uuid.UUID  `gorm:"type:uuid;primary_key" json:"id"`
    OwnerID               uuid.UUID  `gorm:"type:uuid;index;not null" json:"owner_id"`
    Name                  string     `gorm:"type:varchar(200);not null" json:"name"`
    Description           *string    `gorm:"type:text" json:"description,omitempty"`
    CuisineType           string     `gorm:"type:varchar(100);not null" json:"cuisine_type"`
    Phone                 string     `gorm:"type:varchar(50);not null" json:"phone"`
    Email                 string     `gorm:"type:varchar(200);not null" json:"email"`
    AddressID             uuid.UUID  `gorm:"type:uuid;not null" json:"address_id"`
    LogoURL               *string    `gorm:"type:varchar(500)" json:"logo_url,omitempty"`
    CoverImageURL         *string    `gorm:"type:varchar(500)" json:"cover_image_url,omitempty"`
    Rating                float64    `gorm:"default:0" json:"rating"`
    TotalReviews          int        `gorm:"default:0" json:"total_reviews"`
    IsActive              bool       `gorm:"default:true" json:"is_active"`
    IsVerified            bool       `gorm:"default:false" json:"is_verified"`
    VerifiedBy            *uuid.UUID `gorm:"type:uuid" json:"verified_by,omitempty"`
    VerifiedAt            *time.Time `json:"verified_at,omitempty"`
    DeliveryFee           int64      `gorm:"default:0" json:"delivery_fee"`
    MinimumOrder          int64      `gorm:"default:0" json:"minimum_order"`
    EstimatedDeliveryTime int        `json:"estimated_delivery_time"`
    OperatingHours        *string    `gorm:"type:jsonb" json:"operating_hours,omitempty"`
    HasOwnDelivery        bool       `gorm:"default:false" json:"has_own_delivery"`
    CreatedAt             time.Time  `json:"created_at"`
    UpdatedAt             time.Time  `json:"updated_at"`

    Owner                 User       `gorm:"foreignKey:OwnerID" json:"-"`
    Address               Address    `gorm:"foreignKey:AddressID" json:"-"`
}

func (r *Restaurant) BeforeCreate(tx *gorm.DB) error {
    if r.ID == uuid.Nil {
        r.ID = uuid.New()
    }
    return nil
}