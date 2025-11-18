package repositories

import (
    "github.com/North-Pixels-Labs/quick-bite/internal/domain/models"
    "gorm.io/gorm"
)

type OrderNotificationRepository struct { db *gorm.DB }

func NewOrderNotificationRepository(db *gorm.DB) *OrderNotificationRepository { return &OrderNotificationRepository{db: db} }

func (r *OrderNotificationRepository) Create(on *models.OrderNotification) error { return r.db.Create(on).Error }