package models

import (
    "time"
    "github.com/google/uuid"
    "gorm.io/gorm"
)

type Rider struct {
    ID                uuid.UUID  `gorm:"type:uuid;primary_key" json:"id"`
    UserID            uuid.UUID  `gorm:"type:uuid;index;not null" json:"user_id"`
    LicenseNumber     *string    `gorm:"type:varchar(100)" json:"license_number,omitempty"`
    VehicleType       string     `gorm:"type:varchar(20);not null" json:"vehicle_type"`
    VehicleModel      *string    `gorm:"type:varchar(100)" json:"vehicle_model,omitempty"`
    LicensePlate      *string    `gorm:"type:varchar(20)" json:"license_plate,omitempty"`
    IsOnline          bool       `gorm:"default:false" json:"is_online"`
    IsAvailable       bool       `gorm:"default:false" json:"is_available"`
    CurrentLatitude   *float64   `json:"current_latitude,omitempty"`
    CurrentLongitude  *float64   `json:"current_longitude,omitempty"`
    Rating            float64    `gorm:"default:0" json:"rating"`
    TotalDeliveries   int        `gorm:"default:0" json:"total_deliveries"`
    TotalEarnings     int64      `gorm:"default:0" json:"total_earnings"`
    VerificationStatus string    `gorm:"type:varchar(20);default:'pending'" json:"verification_status"`
    VerifiedBy        *uuid.UUID `gorm:"type:uuid" json:"verified_by,omitempty"`
    VerifiedAt        *time.Time `json:"verified_at,omitempty"`
    MobileMoneyNumber *string    `gorm:"type:varchar(20)" json:"mobile_money_number,omitempty"`
    MobileMoneyNetwork *string   `gorm:"type:varchar(20)" json:"mobile_money_network,omitempty"`
    CreatedAt         time.Time  `json:"created_at"`
    UpdatedAt         time.Time  `json:"updated_at"`

    User              User       `gorm:"foreignKey:UserID" json:"-"`
}

func (r *Rider) BeforeCreate(tx *gorm.DB) error {
    if r.ID == uuid.Nil {
        r.ID = uuid.New()
    }
    return nil
}