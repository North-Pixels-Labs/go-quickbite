package models

import (
    "time"
    "github.com/google/uuid"
    "gorm.io/gorm"
)

type MenuItem struct {
    ID              uuid.UUID  `gorm:"type:uuid;primary_key" json:"id"`
    RestaurantID    uuid.UUID  `gorm:"type:uuid;index;not null" json:"restaurant_id"`
    CategoryID      uuid.UUID  `gorm:"type:uuid;index;not null" json:"category_id"`
    Name            string     `gorm:"type:varchar(200);not null" json:"name"`
    Description     *string    `gorm:"type:text" json:"description,omitempty"`
    Price           int64      `gorm:"not null" json:"price"`
    ImageURL        *string    `gorm:"type:varchar(500)" json:"image_url,omitempty"`
    IsAvailable     bool       `gorm:"default:true" json:"is_available"`
    IsVegetarian    bool       `gorm:"default:false" json:"is_vegetarian"`
    IsVegan         bool       `gorm:"default:false" json:"is_vegan"`
    IsGlutenFree    bool       `gorm:"default:false" json:"is_gluten_free"`
    Calories        *int       `json:"calories,omitempty"`
    PreparationTime *int       `json:"preparation_time,omitempty"`
    Ingredients     *string    `gorm:"type:jsonb" json:"ingredients,omitempty"`
    Allergens       *string    `gorm:"type:jsonb" json:"allergens,omitempty"`
    SortOrder       int        `gorm:"default:0" json:"sort_order"`
    CreatedAt       time.Time  `json:"created_at"`
    UpdatedAt       time.Time  `json:"updated_at"`

    Restaurant      Restaurant `gorm:"foreignKey:RestaurantID" json:"-"`
    Category        MenuCategory `gorm:"foreignKey:CategoryID" json:"-"`
}

func (mi *MenuItem) BeforeCreate(tx *gorm.DB) error {
    if mi.ID == uuid.Nil {
        mi.ID = uuid.New()
    }
    return nil
}