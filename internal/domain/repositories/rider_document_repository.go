package repositories

import (
    "github.com/North-Pixels-Labs/quick-bite/internal/domain/models"
    "github.com/google/uuid"
    "gorm.io/gorm"
)

type RiderDocumentRepository struct { db *gorm.DB }

func NewRiderDocumentRepository(db *gorm.DB) *RiderDocumentRepository { return &RiderDocumentRepository{db: db} }

func (r *RiderDocumentRepository) Create(doc *models.RiderDocument) error { return r.db.Create(doc).Error }
func (r *RiderDocumentRepository) ListByRider(riderID uuid.UUID) ([]models.RiderDocument, error) {
    var list []models.RiderDocument
    if err := r.db.Where("rider_id = ?", riderID).Find(&list).Error; err != nil { return nil, err }
    return list, nil
}