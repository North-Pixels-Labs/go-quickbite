package repositories

import (
    "time"
    "github.com/North-Pixels-Labs/quick-bite/internal/domain/models"
    "github.com/google/uuid"
    "gorm.io/gorm"
)

type RiderOrderRequestRepository struct { db *gorm.DB }

func NewRiderOrderRequestRepository(db *gorm.DB) *RiderOrderRequestRepository { return &RiderOrderRequestRepository{db: db} }

func (r *RiderOrderRequestRepository) Create(req *models.RiderOrderRequest) error { return r.db.Create(req).Error }

func (r *RiderOrderRequestRepository) FindForRider(orderID, riderID uuid.UUID) (*models.RiderOrderRequest, error) {
    var v models.RiderOrderRequest
    if err := r.db.First(&v, "order_id = ? AND rider_id = ?", orderID, riderID).Error; err != nil { return nil, err }
    return &v, nil
}

func (r *RiderOrderRequestRepository) Accept(orderID, riderID uuid.UUID) error {
    return r.db.Model(&models.RiderOrderRequest{}).Where("order_id = ? AND rider_id = ?", orderID, riderID).Updates(map[string]interface{}{"status": "accepted", "responded_at": time.Now()}).Error
}

func (r *RiderOrderRequestRepository) ExistsAccepted(orderID uuid.UUID) (bool, error) {
    var count int64
    if err := r.db.Model(&models.RiderOrderRequest{}).Where("order_id = ? AND status = ?", orderID, "accepted").Count(&count).Error; err != nil { return false, err }
    return count > 0, nil
}

func (r *RiderOrderRequestRepository) ListForRider(riderID uuid.UUID) ([]models.RiderOrderRequest, error) {
    var list []models.RiderOrderRequest
    if err := r.db.Where("rider_id = ?", riderID).Order("sent_at DESC").Find(&list).Error; err != nil { return nil, err }
    return list, nil
}

func (r *RiderOrderRequestRepository) MarkViewed(orderID, riderID uuid.UUID) error {
    return r.db.Model(&models.RiderOrderRequest{}).Where("order_id = ? AND rider_id = ?", orderID, riderID).Update("status", "viewed").Error
}

func (r *RiderOrderRequestRepository) Decline(orderID, riderID uuid.UUID) error {
    return r.db.Model(&models.RiderOrderRequest{}).Where("order_id = ? AND rider_id = ?", orderID, riderID).Update("status", "declined").Error
}