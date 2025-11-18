package models

import (
    "time"
    "github.com/google/uuid"
    "gorm.io/gorm"
)

type DeliveryZone struct {
    ID                    uuid.UUID `gorm:"type:uuid;primary_key" json:"id"`
    RestaurantID          uuid.UUID `gorm:"type:uuid;index;not null" json:"restaurant_id"`
    ZoneName              string    `gorm:"type:varchar(100);not null" json:"zone_name"`
    PolygonCoordinates    string    `gorm:"type:jsonb;not null" json:"polygon_coordinates"`
    DeliveryFeeOverride   *int64    `json:"delivery_fee_override,omitempty"`
    EstimatedDeliveryTime *int      `json:"estimated_delivery_time,omitempty"`
    IsActive              bool      `gorm:"default:true" json:"is_active"`
    CreatedAt             time.Time `json:"created_at"`
    UpdatedAt             time.Time `json:"updated_at"`

    Restaurant            Restaurant `gorm:"foreignKey:RestaurantID" json:"-"`
}

func (dz *DeliveryZone) BeforeCreate(tx *gorm.DB) error {
    if dz.ID == uuid.Nil {
        dz.ID = uuid.New()
    }
    return nil
}