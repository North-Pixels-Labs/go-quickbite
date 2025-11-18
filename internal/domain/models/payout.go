package models

import (
    "time"
    "github.com/google/uuid"
    "gorm.io/gorm"
)

type LedgerEntry struct {
    ID         uuid.UUID `gorm:"type:uuid;primary_key" json:"id"`
    EntityType string    `gorm:"type:varchar(20);not null" json:"entity_type"`
    EntityID   uuid.UUID `gorm:"type:uuid;index;not null" json:"entity_id"`
    OrderID    *uuid.UUID `gorm:"type:uuid" json:"order_id,omitempty"`
    Type       string    `gorm:"type:varchar(10);not null" json:"type"`
    Amount     int64     `gorm:"not null" json:"amount"`
    Currency   string    `gorm:"type:varchar(10);default:'GHS'" json:"currency"`
    CreatedAt  time.Time `json:"created_at"`
}

func (l *LedgerEntry) BeforeCreate(tx *gorm.DB) error { if l.ID == uuid.Nil { l.ID = uuid.New() } ; return nil }

type RestaurantPayout struct {
    ID          uuid.UUID `gorm:"type:uuid;primary_key" json:"id"`
    RestaurantID uuid.UUID `gorm:"type:uuid;index;not null" json:"restaurant_id"`
    PeriodStart time.Time `json:"period_start"`
    PeriodEnd   time.Time `json:"period_end"`
    Amount      int64     `gorm:"not null" json:"amount"`
    Currency    string    `gorm:"type:varchar(10);default:'GHS'" json:"currency"`
    Status      string    `gorm:"type:varchar(20);default:'pending'" json:"status"`
    ScheduledAt time.Time `json:"scheduled_at"`
    ProcessedAt *time.Time `json:"processed_at,omitempty"`
    CreatedAt   time.Time `json:"created_at"`
}

func (p *RestaurantPayout) BeforeCreate(tx *gorm.DB) error { if p.ID == uuid.Nil { p.ID = uuid.New() } ; return nil }

type RiderPayout struct {
    ID        uuid.UUID `gorm:"type:uuid;primary_key" json:"id"`
    RiderID   uuid.UUID `gorm:"type:uuid;index;not null" json:"rider_id"`
    PeriodStart time.Time `json:"period_start"`
    PeriodEnd   time.Time `json:"period_end"`
    Amount    int64     `gorm:"not null" json:"amount"`
    Currency  string    `gorm:"type:varchar(10);default:'GHS'" json:"currency"`
    Status    string    `gorm:"type:varchar(20);default:'pending'" json:"status"`
    ScheduledAt time.Time `json:"scheduled_at"`
    ProcessedAt *time.Time `json:"processed_at,omitempty"`
    CreatedAt time.Time `json:"created_at"`
}

func (p *RiderPayout) BeforeCreate(tx *gorm.DB) error { if p.ID == uuid.Nil { p.ID = uuid.New() } ; return nil }