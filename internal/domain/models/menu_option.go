package models

import (
    "time"
    "github.com/google/uuid"
    "gorm.io/gorm"
)

type MenuItemOption struct {
    ID          uuid.UUID `gorm:"type:uuid;primary_key" json:"id"`
    MenuItemID  uuid.UUID `gorm:"type:uuid;index;not null" json:"menu_item_id"`
    Name        string    `gorm:"type:varchar(100);not null" json:"name"`
    Type        string    `gorm:"type:varchar(20);not null" json:"type"`
    IsRequired  bool      `gorm:"default:false" json:"is_required"`
    SortOrder   int       `gorm:"default:0" json:"sort_order"`
    CreatedAt   time.Time `json:"created_at"`
    UpdatedAt   time.Time `json:"updated_at"`

    MenuItem    MenuItem  `gorm:"foreignKey:MenuItemID" json:"-"`
}

func (mo *MenuItemOption) BeforeCreate(tx *gorm.DB) error {
    if mo.ID == uuid.Nil {
        mo.ID = uuid.New()
    }
    return nil
}