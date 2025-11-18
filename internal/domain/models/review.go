package models

import (
    "time"
    "github.com/google/uuid"
    "gorm.io/gorm"
)

type Review struct {
    ID          uuid.UUID `gorm:"type:uuid;primary_key" json:"id"`
    OrderID     uuid.UUID `gorm:"type:uuid;index;not null" json:"order_id"`
    ReviewerID  uuid.UUID `gorm:"type:uuid;index;not null" json:"reviewer_id"`
    RevieweeType string   `gorm:"type:varchar(20);not null" json:"reviewee_type"`
    RevieweeID  uuid.UUID `gorm:"type:uuid;not null" json:"reviewee_id"`
    Rating      int       `gorm:"not null" json:"rating"`
    Comment     *string   `gorm:"type:text" json:"comment,omitempty"`
    IsAnonymous bool      `gorm:"default:false" json:"is_anonymous"`
    CreatedAt   time.Time `json:"created_at"`
    UpdatedAt   time.Time `json:"updated_at"`
}

func (r *Review) BeforeCreate(tx *gorm.DB) error {
    if r.ID == uuid.Nil {
        r.ID = uuid.New()
    }
    return nil
}