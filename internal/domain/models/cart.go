package models

import (
    "time"
    "github.com/google/uuid"
    "gorm.io/gorm"
)

type Cart struct {
    ID           uuid.UUID `gorm:"type:uuid;primary_key" json:"id"`
    UserID       uuid.UUID `gorm:"type:uuid;index;not null" json:"user_id"`
    RestaurantID *uuid.UUID `gorm:"type:uuid" json:"restaurant_id,omitempty"`
    CreatedAt    time.Time `json:"created_at"`
    UpdatedAt    time.Time `json:"updated_at"`
}

func (c *Cart) BeforeCreate(tx *gorm.DB) error {
    if c.ID == uuid.Nil { c.ID = uuid.New() }
    return nil
}

type CartItem struct {
    ID          uuid.UUID `gorm:"type:uuid;primary_key" json:"id"`
    CartID      uuid.UUID `gorm:"type:uuid;index;not null" json:"cart_id"`
    MenuItemID  uuid.UUID `gorm:"type:uuid;index;not null" json:"menu_item_id"`
    Quantity    int       `gorm:"not null" json:"quantity"`
    SelectedOptionValueIDs *string `gorm:"type:jsonb" json:"selected_option_value_ids,omitempty"`
    SpecialInstructions *string `gorm:"type:text" json:"special_instructions,omitempty"`
    UnitPrice   int64     `gorm:"not null" json:"unit_price"`
    TotalPrice  int64     `gorm:"not null" json:"total_price"`
    CreatedAt   time.Time `json:"created_at"`
    UpdatedAt   time.Time `json:"updated_at"`
}

func (ci *CartItem) BeforeCreate(tx *gorm.DB) error {
    if ci.ID == uuid.Nil { ci.ID = uuid.New() }
    return nil
}