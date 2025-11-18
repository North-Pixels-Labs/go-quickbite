package repositories

import (
    "github.com/North-Pixels-Labs/quick-bite/internal/domain/models"
    "github.com/google/uuid"
    "gorm.io/gorm"
)

type FavoriteRepository struct { db *gorm.DB }

func NewFavoriteRepository(db *gorm.DB) *FavoriteRepository { return &FavoriteRepository{db: db} }

func (r *FavoriteRepository) AddRestaurant(userID, restaurantID uuid.UUID) error {
    var existing models.FavoriteRestaurant
    if err := r.db.First(&existing, "user_id = ? AND restaurant_id = ?", userID, restaurantID).Error; err == nil { return nil }
    fr := &models.FavoriteRestaurant{UserID: userID, RestaurantID: restaurantID}
    return r.db.Create(fr).Error
}

func (r *FavoriteRepository) RemoveRestaurant(userID, restaurantID uuid.UUID) error {
    return r.db.Delete(&models.FavoriteRestaurant{}, "user_id = ? AND restaurant_id = ?", userID, restaurantID).Error
}

func (r *FavoriteRepository) ListRestaurants(userID uuid.UUID) ([]models.FavoriteRestaurant, error) {
    var list []models.FavoriteRestaurant
    if err := r.db.Where("user_id = ?", userID).Find(&list).Error; err != nil { return nil, err }
    return list, nil
}