package repositories

import (
    "github.com/North-Pixels-Labs/quick-bite/internal/domain/models"
    "gorm.io/gorm"
)

type SuperAdminActionRepository struct { db *gorm.DB }

func NewSuperAdminActionRepository(db *gorm.DB) *SuperAdminActionRepository { return &SuperAdminActionRepository{db: db} }

func (r *SuperAdminActionRepository) Create(action *models.SuperAdminAction) error {
    return r.db.Create(action).Error
}