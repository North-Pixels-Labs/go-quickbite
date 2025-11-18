package repositories

import (
    "github.com/North-Pixels-Labs/quick-bite/internal/domain/models"
    "github.com/google/uuid"
    "gorm.io/gorm"
)

type RestaurantRepository struct {
    db *gorm.DB
}

func NewRestaurantRepository(db *gorm.DB) *RestaurantRepository {
    return &RestaurantRepository{db: db}
}

func (r *RestaurantRepository) Create(rest *models.Restaurant) error {
    return r.db.Create(rest).Error
}

func (r *RestaurantRepository) Update(rest *models.Restaurant) error {
    return r.db.Save(rest).Error
}

func (r *RestaurantRepository) FindByID(id uuid.UUID) (*models.Restaurant, error) {
    var rest models.Restaurant
    err := r.db.First(&rest, "id = ?", id).Error
    if err != nil {
        return nil, err
    }
    return &rest, nil
}

func (r *RestaurantRepository) ListByOwner(ownerID uuid.UUID) ([]models.Restaurant, error) {
    var list []models.Restaurant
    err := r.db.Where("owner_id = ?", ownerID).Find(&list).Error
    if err != nil {
        return nil, err
    }
    return list, nil
}

func (r *RestaurantRepository) ListActiveVerifiedByCity(city string) ([]models.Restaurant, error) {
    var list []models.Restaurant
    err := r.db.Joins("Address").Where("addresses.city = ? AND restaurants.is_active = ? AND restaurants.is_verified = ?", city, true, true).Find(&list).Error
    if err != nil {
        return nil, err
    }
    return list, nil
}

func (r *RestaurantRepository) ListActiveVerifiedWithAddress() ([]models.Restaurant, error) {
    var list []models.Restaurant
    err := r.db.Preload("Address").Where("is_active = ? AND is_verified = ?", true, true).Find(&list).Error
    if err != nil {
        return nil, err
    }
    return list, nil
}