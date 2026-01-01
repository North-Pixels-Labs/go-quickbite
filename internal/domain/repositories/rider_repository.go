package repositories

import (
    "github.com/North-Pixels-Labs/quick-bite/internal/domain/models"
    "github.com/google/uuid"
    "gorm.io/gorm"
)

type RiderRepository struct { db *gorm.DB }

func NewRiderRepository(db *gorm.DB) *RiderRepository { return &RiderRepository{db: db} }

func (r *RiderRepository) Create(rd *models.Rider) error { return r.db.Create(rd).Error }

func (r *RiderRepository) FindByUserID(userID uuid.UUID) (*models.Rider, error) {
    var rd models.Rider
    if err := r.db.First(&rd, "user_id = ?", userID).Error; err != nil { return nil, err }
    return &rd, nil
}

func (r *RiderRepository) ListOnlineAvailable() ([]models.Rider, error) {
    var list []models.Rider
    if err := r.db.Where("is_online = ? AND is_available = ?", true, true).Find(&list).Error; err != nil { return nil, err }
    return list, nil
}

func (r *RiderRepository) ListAvailableWithinRestaurantZones(restaurantID uuid.UUID) ([]models.Rider, error) {
    var list []models.Rider
    err := r.db.
        Table("riders").
        Select("riders.*").
        Joins("JOIN delivery_zones dz ON dz.restaurant_id = ? AND dz.is_active = ?", restaurantID, true).
        Where("riders.is_online = ? AND riders.is_available = ?", true, true).
        Where("riders.current_latitude IS NOT NULL AND riders.current_longitude IS NOT NULL").
        Where("ST_Contains(ST_SetSRID(ST_GeomFromGeoJSON(dz.polygon_coordinates), 4326), ST_SetSRID(ST_Point(riders.current_longitude, riders.current_latitude), 4326))").
        Group("riders.id").
        Find(&list).Error
    if err != nil { return nil, err }
    return list, nil
}

func (r *RiderRepository) FindByID(id uuid.UUID) (*models.Rider, error) {
    var rd models.Rider
    if err := r.db.First(&rd, "id = ?", id).Error; err != nil { return nil, err }
    return &rd, nil
}

func (r *RiderRepository) Update(rd *models.Rider) error { return r.db.Save(rd).Error }

func (r *RiderRepository) ListByVerificationStatus(status string) ([]models.Rider, error) {
    var list []models.Rider
    if err := r.db.Where("verification_status = ?", status).Find(&list).Error; err != nil { return nil, err }
    return list, nil
}
