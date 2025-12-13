package repositories

import (
    "github.com/North-Pixels-Labs/quick-bite/internal/domain/models"
    "github.com/google/uuid"
    "gorm.io/gorm"
)

type MenuOptionRepository struct {
    db *gorm.DB
}

func NewMenuOptionRepository(db *gorm.DB) *MenuOptionRepository {
    return &MenuOptionRepository{db: db}
}

func (r *MenuOptionRepository) CreateOption(opt *models.MenuItemOption) error {
    return r.db.Create(opt).Error
}

func (r *MenuOptionRepository) ListOptionsByItem(itemID uuid.UUID) ([]models.MenuItemOption, error) {
    var list []models.MenuItemOption
    err := r.db.Where("menu_item_id = ?", itemID).Order("sort_order ASC").Find(&list).Error
    if err != nil { return nil, err }
    return list, nil
}

func (r *MenuOptionRepository) FindOptionByID(id uuid.UUID) (*models.MenuItemOption, error) {
    var opt models.MenuItemOption
    err := r.db.First(&opt, "id = ?", id).Error
    if err != nil { return nil, err }
    return &opt, nil
}

func (r *MenuOptionRepository) UpdateOption(opt *models.MenuItemOption) error {
    return r.db.Save(opt).Error
}

func (r *MenuOptionRepository) DeleteOption(id uuid.UUID) error {
    return r.db.Delete(&models.MenuItemOption{}, "id = ?", id).Error
}

func (r *MenuOptionRepository) CreateValue(val *models.MenuItemOptionValue) error {
    return r.db.Create(val).Error
}

func (r *MenuOptionRepository) ListValuesByOption(optionID uuid.UUID) ([]models.MenuItemOptionValue, error) {
    var list []models.MenuItemOptionValue
    err := r.db.Where("option_id = ?", optionID).Order("sort_order ASC").Find(&list).Error
    if err != nil { return nil, err }
    return list, nil
}

func (r *MenuOptionRepository) FindValueByID(id uuid.UUID) (*models.MenuItemOptionValue, error) {
    var v models.MenuItemOptionValue
    err := r.db.First(&v, "id = ?", id).Error
    if err != nil { return nil, err }
    return &v, nil
}

func (r *MenuOptionRepository) UpdateValue(val *models.MenuItemOptionValue) error {
    return r.db.Save(val).Error
}

func (r *MenuOptionRepository) DeleteValue(id uuid.UUID) error {
    return r.db.Delete(&models.MenuItemOptionValue{}, "id = ?", id).Error
}

func (r *MenuOptionRepository) DeleteValuesByOption(optionID uuid.UUID) error {
    return r.db.Where("option_id = ?", optionID).Delete(&models.MenuItemOptionValue{}).Error
}

func (r *MenuOptionRepository) DeleteOptionsByItem(itemID uuid.UUID) error {
    return r.db.Where("menu_item_id = ?", itemID).Delete(&models.MenuItemOption{}).Error
}