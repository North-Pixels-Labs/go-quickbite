package models

import (
    "time"
    "github.com/google/uuid"
    "gorm.io/gorm"
)

type Payment struct {
    ID                  uuid.UUID `gorm:"type:uuid;primary_key" json:"id"`
    OrderID             uuid.UUID `gorm:"type:uuid;index;not null" json:"order_id"`
    PaymentMethodID     uuid.UUID `gorm:"type:uuid;index;not null" json:"payment_method_id"`
    Amount              int64     `gorm:"not null" json:"amount"`
    Currency            string    `gorm:"type:varchar(10);default:'GHS'" json:"currency"`
    Status              string    `gorm:"type:varchar(20);not null" json:"status"`
    ProviderTransactionID *string `gorm:"type:varchar(255)" json:"provider_transaction_id,omitempty"`
    FailureReason       *string   `gorm:"type:text" json:"failure_reason,omitempty"`
    ProcessedAt         *time.Time `json:"processed_at,omitempty"`
    CreatedAt           time.Time `json:"created_at"`
    UpdatedAt           time.Time `json:"updated_at"`

    Order               Order     `gorm:"foreignKey:OrderID" json:"-"`
    PaymentMethod       PaymentMethod `gorm:"foreignKey:PaymentMethodID" json:"-"`
}

func (p *Payment) BeforeCreate(tx *gorm.DB) error {
    if p.ID == uuid.Nil {
        p.ID = uuid.New()
    }
    return nil
}