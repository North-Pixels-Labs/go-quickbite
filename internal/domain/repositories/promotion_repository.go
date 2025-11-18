package repositories

import (
    "time"
    "github.com/North-Pixels-Labs/quick-bite/internal/domain/models"
    "gorm.io/gorm"
)

type PromotionRepository struct { db *gorm.DB }

func NewPromotionRepository(db *gorm.DB) *PromotionRepository { return &PromotionRepository{db: db} }

func (r *PromotionRepository) FindActiveByCode(code string, now time.Time) (*models.Promotion, error) {
    var p models.Promotion
    if err := r.db.Where("is_active = ? AND start_date <= ? AND end_date >= ?", true, now, now).First(&p, "code = ?", code).Error; err != nil { return nil, err }
    return &p, nil
}

func (r *PromotionRepository) IncrementUsage(id string) error {
    return r.db.Model(&models.Promotion{}).Where("id = ?", id).UpdateColumn("usage_count", gorm.Expr("usage_count + 1")).Error
}

type PromotionUsageRepository struct { db *gorm.DB }

func NewPromotionUsageRepository(db *gorm.DB) *PromotionUsageRepository { return &PromotionUsageRepository{db: db} }

func (r *PromotionUsageRepository) Create(pu *models.PromotionUsage) error { return r.db.Create(pu).Error }

func (r *PromotionUsageRepository) CountForUser(promotionID string, userID string) (int64, error) {
    var count int64
    if err := r.db.Model(&models.PromotionUsage{}).Where("promotion_id = ? AND user_id = ?", promotionID, userID).Count(&count).Error; err != nil { return 0, err }
    return count, nil
}