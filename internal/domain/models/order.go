package models

import (
    "time"
    "github.com/google/uuid"
    "gorm.io/gorm"
)

type OrderStatus string

type Order struct {
    ID                 uuid.UUID  `gorm:"type:uuid;primary_key" json:"id"`
    CustomerID         uuid.UUID  `gorm:"type:uuid;index;not null" json:"customer_id"`
    RestaurantID       uuid.UUID  `gorm:"type:uuid;index;not null" json:"restaurant_id"`
    RiderID            *uuid.UUID `gorm:"type:uuid" json:"rider_id,omitempty"`
    OrderNumber        string     `gorm:"type:varchar(50);uniqueIndex;not null" json:"order_number"`
    DeliveryCode       string     `gorm:"type:varchar(10);not null" json:"delivery_code"`
    QRCode             string     `gorm:"type:varchar(255);not null" json:"qr_code"`
    Status             string     `gorm:"type:varchar(30);not null" json:"status"`
    DeliveryAddressID  uuid.UUID  `gorm:"type:uuid;not null" json:"delivery_address_id"`
    Subtotal           int64      `gorm:"not null" json:"subtotal"`
    DeliveryFee        int64      `gorm:"not null" json:"delivery_fee"`
    TaxAmount          int64      `gorm:"not null" json:"tax_amount"`
    TipAmount          int64      `gorm:"default:0" json:"tip_amount"`
    TotalAmount        int64      `gorm:"not null" json:"total_amount"`
    EstimatedDeliveryTime *time.Time `json:"estimated_delivery_time,omitempty"`
    ActualDeliveryTime    *time.Time `json:"actual_delivery_time,omitempty"`
    SpecialInstructions   *string    `gorm:"type:text" json:"special_instructions,omitempty"`
    ConfirmedBy        *uuid.UUID `gorm:"type:uuid" json:"confirmed_by,omitempty"`
    ConfirmedAt        *time.Time `json:"confirmed_at,omitempty"`
    ReadyAt            *time.Time `json:"ready_at,omitempty"`
    PickedUpAt         *time.Time `json:"picked_up_at,omitempty"`
    DeliveredAt        *time.Time `json:"delivered_at,omitempty"`
    DeliveryConfirmedBy *string   `gorm:"type:varchar(20)" json:"delivery_confirmed_by,omitempty"`
    UsesPlatformDelivery bool     `gorm:"default:true" json:"uses_platform_delivery"`
    CreatedAt          time.Time  `json:"created_at"`
    UpdatedAt          time.Time  `json:"updated_at"`

    Customer           User       `gorm:"foreignKey:CustomerID" json:"-"`
    Restaurant         Restaurant `gorm:"foreignKey:RestaurantID" json:"-"`
    Rider              *Rider     `gorm:"foreignKey:RiderID" json:"-"`
    DeliveryAddress    Address    `gorm:"foreignKey:DeliveryAddressID" json:"-"`
}

func (o *Order) BeforeCreate(tx *gorm.DB) error {
    if o.ID == uuid.Nil {
        o.ID = uuid.New()
    }
    return nil
}