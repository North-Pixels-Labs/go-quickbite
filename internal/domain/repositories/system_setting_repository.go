package repositories

import (
    "github.com/North-Pixels-Labs/quick-bite/internal/domain/models"
    "gorm.io/gorm"
)

type SystemSettingRepository struct { db *gorm.DB }

func NewSystemSettingRepository(db *gorm.DB) *SystemSettingRepository { return &SystemSettingRepository{db: db} }

func (r *SystemSettingRepository) ListAll() ([]models.SystemSetting, error) {
    var list []models.SystemSetting
    if err := r.db.Order("key ASC").Find(&list).Error; err != nil { return nil, err }
    return list, nil
}

func (r *SystemSettingRepository) FindByKey(key string) (*models.SystemSetting, error) {
    var ss models.SystemSetting
    if err := r.db.First(&ss, "key = ?", key).Error; err != nil { return nil, err }
    return &ss, nil
}

func (r *SystemSettingRepository) Create(ss *models.SystemSetting) error { return r.db.Create(ss).Error }

func (r *SystemSettingRepository) Update(ss *models.SystemSetting) error { return r.db.Save(ss).Error }