package repositories

import (
    "github.com/North-Pixels-Labs/quick-bite/internal/domain/models"
    "github.com/google/uuid"
    "gorm.io/gorm"
    "gorm.io/gorm/clause"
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

func (r *RestaurantRepository) ListByVerification(isVerified bool) ([]models.Restaurant, error) {
    var list []models.Restaurant
    if err := r.db.Where("is_verified = ?", isVerified).Find(&list).Error; err != nil { return nil, err }
    return list, nil
}

type nearbyRestaurantRow struct {
    models.Restaurant
}

func (r *RestaurantRepository) ListActiveVerifiedByPointInZones(lat, lng float64) ([]models.Restaurant, error) {
    var list []models.Restaurant
    err := r.db.
        Table("restaurants").
        Select("restaurants.*").
        Joins("JOIN delivery_zones dz ON dz.restaurant_id = restaurants.id AND dz.is_active = ?", true).
        Joins("JOIN addresses a ON a.id = restaurants.address_id").
        Where("restaurants.is_active = ? AND restaurants.is_verified = ?", true, true).
        Where("a.latitude IS NOT NULL AND a.longitude IS NOT NULL").
        Where("ST_Contains(ST_SetSRID(ST_GeomFromGeoJSON(dz.polygon_coordinates), 4326), ST_SetSRID(ST_Point(?, ?), 4326))", lng, lat).
        Order(clause.Expr{SQL: "ST_Distance(ST_SetSRID(ST_Point(a.longitude, a.latitude),4326), ST_SetSRID(ST_Point(?, ?),4326)) ASC", Vars: []interface{}{lng, lat}}).
        Find(&list).Error
    if err != nil {
        return nil, err
    }
    return list, nil
}