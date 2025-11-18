package repositories

import (
    "github.com/North-Pixels-Labs/quick-bite/internal/domain/models"
    "github.com/google/uuid"
    "gorm.io/gorm"
)

type OrderRepository struct {
    db *gorm.DB
}

func NewOrderRepository(db *gorm.DB) *OrderRepository {
    return &OrderRepository{db: db}
}

func (r *OrderRepository) Create(order *models.Order) error {
    return r.db.Create(order).Error
}

func (r *OrderRepository) AddItem(item *models.OrderItem) error {
    return r.db.Create(item).Error
}

func (r *OrderRepository) AddItemOption(opt *models.OrderItemOption) error {
    return r.db.Create(opt).Error
}

func (r *OrderRepository) AddStatusHistory(h *models.OrderStatusHistory) error {
    return r.db.Create(h).Error
}

func (r *OrderRepository) Update(order *models.Order) error {
    return r.db.Save(order).Error
}

func (r *OrderRepository) FindByID(id uuid.UUID) (*models.Order, error) {
    var o models.Order
    err := r.db.First(&o, "id = ?", id).Error
    if err != nil { return nil, err }
    return &o, nil
}