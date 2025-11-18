package models

import (
    "time"
    "github.com/google/uuid"
    "gorm.io/gorm"
)

type FavoriteRestaurant struct {
    ID           uuid.UUID `gorm:"type:uuid;primary_key" json:"id"`
    UserID       uuid.UUID `gorm:"type:uuid;index;not null" json:"user_id"`
    RestaurantID uuid.UUID `gorm:"type:uuid;index;not null" json:"restaurant_id"`
    CreatedAt    time.Time `json:"created_at"`
}

func (f *FavoriteRestaurant) BeforeCreate(tx *gorm.DB) error { if f.ID == uuid.Nil { f.ID = uuid.New() } ; return nil }