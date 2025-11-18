package repositories

import (
    "github.com/North-Pixels-Labs/quick-bite/internal/domain/models"
    "github.com/google/uuid"
    "gorm.io/gorm"
)

type LedgerRepository struct { db *gorm.DB }

func NewLedgerRepository(db *gorm.DB) *LedgerRepository { return &LedgerRepository{db: db} }
func (r *LedgerRepository) Create(e *models.LedgerEntry) error { return r.db.Create(e).Error }

type RestaurantPayoutRepository struct { db *gorm.DB }
func NewRestaurantPayoutRepository(db *gorm.DB) *RestaurantPayoutRepository { return &RestaurantPayoutRepository{db: db} }
func (r *RestaurantPayoutRepository) ListPending() ([]models.RestaurantPayout, error) {
    var list []models.RestaurantPayout
    if err := r.db.Where("status = ?", "pending").Find(&list).Error; err != nil { return nil, err }
    return list, nil
}
func (r *RestaurantPayoutRepository) Create(p *models.RestaurantPayout) error { return r.db.Create(p).Error }
func (r *RestaurantPayoutRepository) Update(p *models.RestaurantPayout) error { return r.db.Save(p).Error }
func (r *RestaurantPayoutRepository) ListByRestaurant(id uuid.UUID) ([]models.RestaurantPayout, error) {
    var list []models.RestaurantPayout
    if err := r.db.Where("restaurant_id = ?", id).Find(&list).Error; err != nil { return nil, err }
    return list, nil
}

type RiderPayoutRepository struct { db *gorm.DB }
func NewRiderPayoutRepository(db *gorm.DB) *RiderPayoutRepository { return &RiderPayoutRepository{db: db} }
func (r *RiderPayoutRepository) ListPending() ([]models.RiderPayout, error) {
    var list []models.RiderPayout
    if err := r.db.Where("status = ?", "pending").Find(&list).Error; err != nil { return nil, err }
    return list, nil
}
func (r *RiderPayoutRepository) Create(p *models.RiderPayout) error { return r.db.Create(p).Error }
func (r *RiderPayoutRepository) Update(p *models.RiderPayout) error { return r.db.Save(p).Error }
func (r *RiderPayoutRepository) ListByRider(id uuid.UUID) ([]models.RiderPayout, error) {
    var list []models.RiderPayout
    if err := r.db.Where("rider_id = ?", id).Find(&list).Error; err != nil { return nil, err }
    return list, nil
}