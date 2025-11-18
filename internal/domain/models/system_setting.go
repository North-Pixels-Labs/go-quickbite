package models

import (
    "time"
    "github.com/google/uuid"
    "gorm.io/gorm"
)

type SystemSetting struct {
    ID        uuid.UUID `gorm:"type:uuid;primary_key" json:"id"`
    Key       string    `gorm:"type:varchar(100);uniqueIndex;not null" json:"key"`
    Value     string    `gorm:"type:text;not null" json:"value"`
    Description *string `gorm:"type:text" json:"description,omitempty"`
    DataType  string    `gorm:"type:varchar(20);not null" json:"data_type"`
    IsPublic  bool      `gorm:"default:false" json:"is_public"`
    UpdatedBy uuid.UUID `gorm:"type:uuid;not null" json:"updated_by"`
    UpdatedAt time.Time `json:"updated_at"`
    CreatedAt time.Time `json:"created_at"`
}

func (ss *SystemSetting) BeforeCreate(tx *gorm.DB) error {
    if ss.ID == uuid.Nil {
        ss.ID = uuid.New()
    }
    return nil
}