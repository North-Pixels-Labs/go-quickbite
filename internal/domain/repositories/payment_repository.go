package repositories

import (
    "github.com/North-Pixels-Labs/quick-bite/internal/domain/models"
    "github.com/google/uuid"
    "gorm.io/gorm"
)

type PaymentRepository struct { db *gorm.DB }

func NewPaymentRepository(db *gorm.DB) *PaymentRepository { return &PaymentRepository{db: db} }

func (r *PaymentRepository) CreateMethod(pm *models.PaymentMethod) error { return r.db.Create(pm).Error }
func (r *PaymentRepository) CreatePayment(p *models.Payment) error { return r.db.Create(p).Error }
func (r *PaymentRepository) UpdatePayment(p *models.Payment) error { return r.db.Save(p).Error }
func (r *PaymentRepository) FindPaymentByID(id uuid.UUID) (*models.Payment, error) {
    var p models.Payment
    if err := r.db.First(&p, "id = ?", id).Error; err != nil { return nil, err }
    return &p, nil
}

func (r *PaymentRepository) FindByProviderReference(ref string) (*models.Payment, error) {
    var p models.Payment
    if err := r.db.First(&p, "provider_transaction_id = ?", ref).Error; err != nil { return nil, err }
    return &p, nil
}