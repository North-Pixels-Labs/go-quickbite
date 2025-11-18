package repositories

import (
    "github.com/North-Pixels-Labs/quick-bite/internal/domain/models"
    "github.com/google/uuid"
    "gorm.io/gorm"
)

type RiderRepository struct { db *gorm.DB }

func NewRiderRepository(db *gorm.DB) *RiderRepository { return &RiderRepository{db: db} }

func (r *RiderRepository) FindByUserID(userID uuid.UUID) (*models.Rider, error) {
    var rd models.Rider
    if err := r.db.First(&rd, "user_id = ?", userID).Error; err != nil { return nil, err }
    return &rd, nil
}