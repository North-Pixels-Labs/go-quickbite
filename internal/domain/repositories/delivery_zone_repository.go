package repositories

import (
    "github.com/North-Pixels-Labs/quick-bite/internal/domain/models"
    "github.com/google/uuid"
    "gorm.io/gorm"
)

type DeliveryZoneRepository struct {
    db *gorm.DB
}

func NewDeliveryZoneRepository(db *gorm.DB) *DeliveryZoneRepository {
    return &DeliveryZoneRepository{db: db}
}

func (r *DeliveryZoneRepository) Create(zone *models.DeliveryZone) error {
    return r.db.Create(zone).Error
}

func (r *DeliveryZoneRepository) Update(zone *models.DeliveryZone) error {
    return r.db.Save(zone).Error
}

func (r *DeliveryZoneRepository) ListByRestaurant(restaurantID uuid.UUID) ([]models.DeliveryZone, error) {
    var list []models.DeliveryZone
    err := r.db.Where("restaurant_id = ? AND is_active = ?", restaurantID, true).Find(&list).Error
    if err != nil {
        return nil, err
    }
    return list, nil
}

func (r *DeliveryZoneRepository) FindByID(id uuid.UUID) (*models.DeliveryZone, error) {
    var zone models.DeliveryZone
    err := r.db.First(&zone, "id = ?", id).Error
    if err != nil {
        return nil, err
    }
    return &zone, nil
}