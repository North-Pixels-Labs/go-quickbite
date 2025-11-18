package models

import (
    "time"
    "github.com/google/uuid"
    "gorm.io/gorm"
)

type OrderAnalytics struct {
    ID                 uuid.UUID `gorm:"type:uuid;primary_key" json:"id"`
    Date               time.Time `gorm:"index;not null" json:"date"`
    RestaurantID       *uuid.UUID `gorm:"type:uuid" json:"restaurant_id,omitempty"`
    RiderID            *uuid.UUID `gorm:"type:uuid" json:"rider_id,omitempty"`
    TotalOrders        int        `gorm:"default:0" json:"total_orders"`
    TotalRevenue       int64      `gorm:"default:0" json:"total_revenue"`
    AverageOrderValue  int64      `gorm:"default:0" json:"average_order_value"`
    AverageDeliveryTime int       `gorm:"default:0" json:"average_delivery_time"`
    CancellationRate   float64    `gorm:"default:0" json:"cancellation_rate"`
    CreatedAt          time.Time  `json:"created_at"`
}

func (oa *OrderAnalytics) BeforeCreate(tx *gorm.DB) error {
    if oa.ID == uuid.Nil {
        oa.ID = uuid.New()
    }
    return nil
}