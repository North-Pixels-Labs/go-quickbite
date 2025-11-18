package models

import (
    "time"
    "github.com/google/uuid"
    "gorm.io/gorm"
)

type RiderDocument struct {
    ID                 uuid.UUID `gorm:"type:uuid;primary_key" json:"id"`
    RiderID            uuid.UUID `gorm:"type:uuid;index;not null" json:"rider_id"`
    DocumentType       string    `gorm:"type:varchar(50);not null" json:"document_type"`
    DocumentURL        string    `gorm:"type:varchar(500);not null" json:"document_url"`
    ExpiryDate         *time.Time `json:"expiry_date,omitempty"`
    VerificationStatus string    `gorm:"type:varchar(20);default:'pending'" json:"verification_status"`
    CreatedAt          time.Time `json:"created_at"`
    UpdatedAt          time.Time `json:"updated_at"`

    Rider              Rider     `gorm:"foreignKey:RiderID" json:"-"`
}

func (rd *RiderDocument) BeforeCreate(tx *gorm.DB) error {
    if rd.ID == uuid.Nil {
        rd.ID = uuid.New()
    }
    return nil
}