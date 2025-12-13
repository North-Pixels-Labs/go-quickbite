package repositories

import (
    "github.com/North-Pixels-Labs/quick-bite/internal/domain/models"
    "github.com/google/uuid"
    "gorm.io/gorm"
)

type MenuRepository struct {
    db *gorm.DB
}

func NewMenuRepository(db *gorm.DB) *MenuRepository {
    return &MenuRepository{db: db}
}

func (r *MenuRepository) CreateCategory(cat *models.MenuCategory) error {
    return r.db.Create(cat).Error
}

func (r *MenuRepository) UpdateCategory(cat *models.MenuCategory) error {
    return r.db.Save(cat).Error
}

func (r *MenuRepository) FindCategoryByID(id uuid.UUID) (*models.MenuCategory, error) {
    var cat models.MenuCategory
    err := r.db.First(&cat, "id = ?", id).Error
    if err != nil {
        return nil, err
    }
    return &cat, nil
}

func (r *MenuRepository) DeleteCategory(id uuid.UUID) error {
    return r.db.Delete(&models.MenuCategory{}, "id = ?", id).Error
}

func (r *MenuRepository) ListCategoriesByRestaurant(restaurantID uuid.UUID) ([]models.MenuCategory, error) {
    var list []models.MenuCategory
    err := r.db.Where("restaurant_id = ? AND is_active = ?", restaurantID, true).Order("sort_order ASC").Find(&list).Error
    if err != nil {
        return nil, err
    }
    return list, nil
}

func (r *MenuRepository) CreateItem(item *models.MenuItem) error {
    return r.db.Create(item).Error
}

func (r *MenuRepository) UpdateItem(item *models.MenuItem) error {
    return r.db.Save(item).Error
}

func (r *MenuRepository) DeleteItem(id uuid.UUID) error {
    return r.db.Delete(&models.MenuItem{}, "id = ?", id).Error
}

func (r *MenuRepository) ListItemsByRestaurant(restaurantID uuid.UUID) ([]models.MenuItem, error) {
    var list []models.MenuItem
    err := r.db.Where("restaurant_id = ? AND is_available = ?", restaurantID, true).Order("sort_order ASC").Find(&list).Error
    if err != nil {
        return nil, err
    }
    return list, nil
}

func (r *MenuRepository) ListItemsByCategory(categoryID uuid.UUID) ([]models.MenuItem, error) {
    var list []models.MenuItem
    err := r.db.Where("category_id = ?", categoryID).Order("sort_order ASC").Find(&list).Error
    if err != nil {
        return nil, err
    }
    return list, nil
}

func (r *MenuRepository) FindItemByID(id uuid.UUID) (*models.MenuItem, error) {
    var item models.MenuItem
    err := r.db.First(&item, "id = ?", id).Error
    if err != nil {
        return nil, err
    }
    return &item, nil
}