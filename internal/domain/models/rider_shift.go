package models

import (
    "time"
    "github.com/google/uuid"
    "gorm.io/gorm"
)

type RiderShift struct {
    ID        uuid.UUID `gorm:"type:uuid;primary_key" json:"id"`
    RiderID   uuid.UUID `gorm:"type:uuid;index;not null" json:"rider_id"`
    Status    string    `gorm:"type:varchar(20);not null" json:"status"`
    StartTime time.Time `json:"start_time"`
    EndTime   *time.Time `json:"end_time,omitempty"`
    CreatedAt time.Time `json:"created_at"`
}

func (s *RiderShift) BeforeCreate(tx *gorm.DB) error { if s.ID == uuid.Nil { s.ID = uuid.New() } ; return nil }