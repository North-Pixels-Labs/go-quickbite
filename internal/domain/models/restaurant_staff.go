package models

import (
    "time"
    "github.com/google/uuid"
    "gorm.io/gorm"
)

type RestaurantStaff struct {
    ID           uuid.UUID  `gorm:"type:uuid;primary_key" json:"id"`
    RestaurantID uuid.UUID  `gorm:"type:uuid;index;not null" json:"restaurant_id"`
    UserID       uuid.UUID  `gorm:"type:uuid;index;not null" json:"user_id"`
    Role         string     `gorm:"type:varchar(50);not null" json:"role"`
    Permissions  *string    `gorm:"type:jsonb" json:"permissions,omitempty"`
    IsActive     bool       `gorm:"default:true" json:"is_active"`
    HiredAt      time.Time  `json:"hired_at"`
    CreatedBy    uuid.UUID  `gorm:"type:uuid;not null" json:"created_by"`
    CreatedAt    time.Time  `json:"created_at"`
    UpdatedAt    time.Time  `json:"updated_at"`

    Restaurant   Restaurant `gorm:"foreignKey:RestaurantID" json:"-"`
    User         User       `gorm:"foreignKey:UserID" json:"-"`
}

func (rs *RestaurantStaff) BeforeCreate(tx *gorm.DB) error {
    if rs.ID == uuid.Nil {
        rs.ID = uuid.New()
    }
    return nil
}