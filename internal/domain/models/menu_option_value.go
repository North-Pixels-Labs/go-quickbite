package models

import (
    "time"
    "github.com/google/uuid"
    "gorm.io/gorm"
)

type MenuItemOptionValue struct {
    ID        uuid.UUID `gorm:"type:uuid;primary_key" json:"id"`
    OptionID  uuid.UUID `gorm:"type:uuid;index;not null" json:"option_id"`
    Name      string    `gorm:"type:varchar(100);not null" json:"name"`
    PriceModifier int64 `gorm:"default:0" json:"price_modifier"`
    IsDefault bool     `gorm:"default:false" json:"is_default"`
    SortOrder int      `gorm:"default:0" json:"sort_order"`
    CreatedAt time.Time `json:"created_at"`
    UpdatedAt time.Time `json:"updated_at"`

    Option    MenuItemOption `gorm:"foreignKey:OptionID" json:"-"`
}

func (mv *MenuItemOptionValue) BeforeCreate(tx *gorm.DB) error {
    if mv.ID == uuid.Nil {
        mv.ID = uuid.New()
    }
    return nil
}