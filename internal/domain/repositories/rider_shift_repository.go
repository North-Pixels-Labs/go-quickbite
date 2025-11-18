package repositories

import (
    "time"
    "github.com/North-Pixels-Labs/quick-bite/internal/domain/models"
    "github.com/google/uuid"
    "gorm.io/gorm"
)

type RiderShiftRepository struct { db *gorm.DB }

func NewRiderShiftRepository(db *gorm.DB) *RiderShiftRepository { return &RiderShiftRepository{db: db} }

func (r *RiderShiftRepository) Create(s *models.RiderShift) error { return r.db.Create(s).Error }
func (r *RiderShiftRepository) Update(s *models.RiderShift) error { return r.db.Save(s).Error }
func (r *RiderShiftRepository) ListByRider(riderID uuid.UUID) ([]models.RiderShift, error) {
    var list []models.RiderShift
    if err := r.db.Where("rider_id = ?", riderID).Order("start_time DESC").Find(&list).Error; err != nil { return nil, err }
    return list, nil
}
func (r *RiderShiftRepository) FindActiveByRider(riderID uuid.UUID) (*models.RiderShift, error) {
    var s models.RiderShift
    if err := r.db.First(&s, "rider_id = ? AND status = ?", riderID, "active").Error; err != nil { return nil, err }
    return &s, nil
}
func (r *RiderShiftRepository) ListBetween(riderID uuid.UUID, start, end time.Time) ([]models.RiderShift, error) {
    var list []models.RiderShift
    if err := r.db.Where("rider_id = ? AND start_time >= ? AND start_time <= ?", riderID, start, end).Find(&list).Error; err != nil { return nil, err }
    return list, nil
}