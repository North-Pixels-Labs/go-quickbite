package repositories

import (
    "github.com/North-Pixels-Labs/quick-bite/internal/domain/models"
    "github.com/google/uuid"
    "gorm.io/gorm"
)

type RestaurantStaffRepository struct {
    db *gorm.DB
}

func NewRestaurantStaffRepository(db *gorm.DB) *RestaurantStaffRepository {
    return &RestaurantStaffRepository{db: db}
}

func (r *RestaurantStaffRepository) Create(staff *models.RestaurantStaff) error {
    return r.db.Create(staff).Error
}

func (r *RestaurantStaffRepository) Update(staff *models.RestaurantStaff) error {
    return r.db.Save(staff).Error
}

func (r *RestaurantStaffRepository) ListByRestaurant(restaurantID uuid.UUID) ([]models.RestaurantStaff, error) {
    var list []models.RestaurantStaff
    err := r.db.Where("restaurant_id = ?", restaurantID).Find(&list).Error
    if err != nil {
        return nil, err
    }
    return list, nil
}

func (r *RestaurantStaffRepository) FindByID(id uuid.UUID) (*models.RestaurantStaff, error) {
    var s models.RestaurantStaff
    err := r.db.First(&s, "id = ?", id).Error
    if err != nil {
        return nil, err
    }
    return &s, nil
}

func (r *RestaurantStaffRepository) ExistsForUserAndRestaurant(userID, restaurantID uuid.UUID) (bool, error) {
    var count int64
    if err := r.db.Model(&models.RestaurantStaff{}).Where("user_id = ? AND restaurant_id = ? AND is_active = ?", userID, restaurantID, true).Count(&count).Error; err != nil {
        return false, err
    }
    return count > 0, nil
}

func (r *RestaurantStaffRepository) Delete(id uuid.UUID) error {
    return r.db.Delete(&models.RestaurantStaff{}, "id = ?", id).Error
}