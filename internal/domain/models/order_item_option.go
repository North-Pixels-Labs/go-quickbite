package models

import (
    "time"
    "github.com/google/uuid"
    "gorm.io/gorm"
)

type OrderItemOption struct {
    ID            uuid.UUID `gorm:"type:uuid;primary_key" json:"id"`
    OrderItemID   uuid.UUID `gorm:"type:uuid;index;not null" json:"order_item_id"`
    OptionValueID uuid.UUID `gorm:"type:uuid;index;not null" json:"option_value_id"`
    PriceModifier int64     `gorm:"not null" json:"price_modifier"`
    CreatedAt     time.Time `json:"created_at"`

    OrderItem     OrderItem `gorm:"foreignKey:OrderItemID" json:"-"`
    OptionValue   MenuItemOptionValue `gorm:"foreignKey:OptionValueID" json:"-"`
}

func (oio *OrderItemOption) BeforeCreate(tx *gorm.DB) error {
    if oio.ID == uuid.Nil {
        oio.ID = uuid.New()
    }
    return nil
}