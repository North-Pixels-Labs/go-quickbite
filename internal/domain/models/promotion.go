package models

import (
    "time"
    "github.com/google/uuid"
    "gorm.io/gorm"
)

type Promotion struct {
    ID                 uuid.UUID `gorm:"type:uuid;primary_key" json:"id"`
    Code               *string   `gorm:"type:varchar(50);uniqueIndex" json:"code,omitempty"`
    Name               string    `gorm:"type:varchar(200);not null" json:"name"`
    Description        *string   `gorm:"type:text" json:"description,omitempty"`
    Type               string    `gorm:"type:varchar(20);not null" json:"type"`
    Value              int64     `gorm:"not null" json:"value"`
    MinimumOrderAmount *int64    `json:"minimum_order_amount,omitempty"`
    MaximumDiscount    *int64    `json:"maximum_discount,omitempty"`
    UsageLimit         *int      `json:"usage_limit,omitempty"`
    UsageCount         int       `gorm:"default:0" json:"usage_count"`
    UserUsageLimit     *int      `json:"user_usage_limit,omitempty"`
    ApplicableTo       string    `gorm:"type:varchar(30);not null" json:"applicable_to"`
    StartDate          time.Time `json:"start_date"`
    EndDate            time.Time `json:"end_date"`
    IsActive           bool      `gorm:"default:true" json:"is_active"`
    CreatedAt          time.Time `json:"created_at"`
    UpdatedAt          time.Time `json:"updated_at"`
}

func (p *Promotion) BeforeCreate(tx *gorm.DB) error {
    if p.ID == uuid.Nil { p.ID = uuid.New() }
    return nil
}

type PromotionUsage struct {
    ID           uuid.UUID `gorm:"type:uuid;primary_key" json:"id"`
    PromotionID  uuid.UUID `gorm:"type:uuid;index;not null" json:"promotion_id"`
    UserID       uuid.UUID `gorm:"type:uuid;index;not null" json:"user_id"`
    OrderID      uuid.UUID `gorm:"type:uuid;index;not null" json:"order_id"`
    DiscountAmount int64   `gorm:"not null" json:"discount_amount"`
    CreatedAt    time.Time `json:"created_at"`
}

func (pu *PromotionUsage) BeforeCreate(tx *gorm.DB) error {
    if pu.ID == uuid.Nil { pu.ID = uuid.New() }
    return nil
}