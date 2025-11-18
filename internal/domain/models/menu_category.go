package models

import (
    "time"
    "github.com/google/uuid"
    "gorm.io/gorm"
)

type MenuCategory struct {
    ID           uuid.UUID  `gorm:"type:uuid;primary_key" json:"id"`
    RestaurantID uuid.UUID  `gorm:"type:uuid;index;not null" json:"restaurant_id"`
    Name         string     `gorm:"type:varchar(100);not null" json:"name"`
    Description  *string    `gorm:"type:text" json:"description,omitempty"`
    SortOrder    int        `gorm:"default:0" json:"sort_order"`
    IsActive     bool       `gorm:"default:true" json:"is_active"`
    CreatedAt    time.Time  `json:"created_at"`
    UpdatedAt    time.Time  `json:"updated_at"`

    Restaurant   Restaurant `gorm:"foreignKey:RestaurantID" json:"-"`
}

func (mc *MenuCategory) BeforeCreate(tx *gorm.DB) error {
    if mc.ID == uuid.Nil {
        mc.ID = uuid.New()
    }
    return nil
}