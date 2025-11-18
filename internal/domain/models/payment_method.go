package models

import (
    "time"
    "github.com/google/uuid"
    "gorm.io/gorm"
)

type PaymentMethod struct {
    ID        uuid.UUID `gorm:"type:uuid;primary_key" json:"id"`
    UserID    uuid.UUID `gorm:"type:uuid;index;not null" json:"user_id"`
    Type      string    `gorm:"type:varchar(30);not null" json:"type"`
    Provider  string    `gorm:"type:varchar(50);not null" json:"provider"`
    ProviderPaymentMethodID *string `gorm:"type:varchar(255)" json:"provider_payment_method_id,omitempty"`
    PhoneNumber *string  `gorm:"type:varchar(20)" json:"phone_number,omitempty"`
    Network     *string  `gorm:"type:varchar(20)" json:"network,omitempty"`
    LastFourDigits *string `gorm:"type:varchar(4)" json:"last_four_digits,omitempty"`
    ExpiryMonth *int     `json:"expiry_month,omitempty"`
    ExpiryYear  *int     `json:"expiry_year,omitempty"`
    CardholderName *string `gorm:"type:varchar(100)" json:"cardholder_name,omitempty"`
    AccountName   *string  `gorm:"type:varchar(100)" json:"account_name,omitempty"`
    IsDefault  bool      `gorm:"default:false" json:"is_default"`
    IsActive   bool      `gorm:"default:true" json:"is_active"`
    CreatedAt  time.Time `json:"created_at"`
    UpdatedAt  time.Time `json:"updated_at"`

    User       User      `gorm:"foreignKey:UserID" json:"-"`
}

func (pm *PaymentMethod) BeforeCreate(tx *gorm.DB) error {
    if pm.ID == uuid.Nil {
        pm.ID = uuid.New()
    }
    return nil
}