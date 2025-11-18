package repositories

import (
    "github.com/North-Pixels-Labs/quick-bite/internal/domain/models"
    "github.com/google/uuid"
    "gorm.io/gorm"
)

type ReviewRepository struct { db *gorm.DB }

func NewReviewRepository(db *gorm.DB) *ReviewRepository { return &ReviewRepository{db: db} }
func (r *ReviewRepository) Create(rv *models.Review) error { return r.db.Create(rv).Error }
func (r *ReviewRepository) StatsForRestaurant(restaurantID uuid.UUID) (count int64, avg float64, err error) {
    type row struct{ C int64; A float64 }
    var res row
    err = r.db.Model(&models.Review{}).Select("COUNT(*) as c, COALESCE(AVG(rating),0) as a").Where("reviewee_type = ? AND reviewee_id = ?", "restaurant", restaurantID).Scan(&res).Error
    return res.C, res.A, err
}
func (r *ReviewRepository) StatsForRider(riderID uuid.UUID) (count int64, avg float64, err error) {
    type row struct{ C int64; A float64 }
    var res row
    err = r.db.Model(&models.Review{}).Select("COUNT(*) as c, COALESCE(AVG(rating),0) as a").Where("reviewee_type = ? AND reviewee_id = ?", "rider", riderID).Scan(&res).Error
    return res.C, res.A, err
}