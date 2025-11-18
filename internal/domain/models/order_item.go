package models

import (
    "time"
    "github.com/google/uuid"
    "gorm.io/gorm"
)

type OrderItem struct {
    ID           uuid.UUID `gorm:"type:uuid;primary_key" json:"id"`
    OrderID      uuid.UUID `gorm:"type:uuid;index;not null" json:"order_id"`
    MenuItemID   uuid.UUID `gorm:"type:uuid;index;not null" json:"menu_item_id"`
    Quantity     int       `gorm:"not null" json:"quantity"`
    UnitPrice    int64     `gorm:"not null" json:"unit_price"`
    TotalPrice   int64     `gorm:"not null" json:"total_price"`
    SpecialInstructions *string `gorm:"type:text" json:"special_instructions,omitempty"`
    CreatedAt    time.Time `json:"created_at"`

    Order        Order     `gorm:"foreignKey:OrderID" json:"-"`
    MenuItem     MenuItem  `gorm:"foreignKey:MenuItemID" json:"-"`
}

func (oi *OrderItem) BeforeCreate(tx *gorm.DB) error {
    if oi.ID == uuid.Nil {
        oi.ID = uuid.New()
    }
    return nil
}