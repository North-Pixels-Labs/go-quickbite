package repositories

import (
    "time"
    "github.com/North-Pixels-Labs/quick-bite/internal/domain/models"
    "github.com/google/uuid"
    "gorm.io/gorm"
)

type NotificationRepository struct { db *gorm.DB }

func NewNotificationRepository(db *gorm.DB) *NotificationRepository { return &NotificationRepository{db: db} }

func (r *NotificationRepository) Create(n *models.Notification) error { return r.db.Create(n).Error }

func (r *NotificationRepository) ListForUser(userID uuid.UUID, limit int) ([]models.Notification, error) {
    var ns []models.Notification
    q := r.db.Where("user_id = ?", userID).Order("created_at DESC")
    if limit > 0 { q = q.Limit(limit) }
    if err := q.Find(&ns).Error; err != nil { return nil, err }
    return ns, nil
}

func (r *NotificationRepository) MarkRead(userID, id uuid.UUID) error {
    var n models.Notification
    if err := r.db.First(&n, "id = ? AND user_id = ?", id, userID).Error; err != nil { return err }
    if n.IsRead { return nil }
    t := time.Now()
    n.IsRead = true
    n.ReadAt = &t
    return r.db.Save(&n).Error
}