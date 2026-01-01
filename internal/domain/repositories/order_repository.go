package repositories

import (
    "github.com/North-Pixels-Labs/quick-bite/internal/domain/models"
    "github.com/google/uuid"
    "gorm.io/gorm"
    "time"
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

func (r *OrderRepository) ListStatusHistory(orderID uuid.UUID) ([]models.OrderStatusHistory, error) {
    var hs []models.OrderStatusHistory
    if err := r.db.Where("order_id = ?", orderID).Order("created_at ASC").Find(&hs).Error; err != nil { return nil, err }
    return hs, nil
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

func (r *OrderRepository) ListActiveByRider(riderID uuid.UUID) ([]models.Order, error) {
    var list []models.Order
    if err := r.db.Where("rider_id = ? AND status IN ?", riderID, []string{"picked_up", "out_for_delivery"}).Find(&list).Error; err != nil { return nil, err }
    return list, nil
}

func (r *OrderRepository) SumDeliveryFeeByRiderBetween(riderID uuid.UUID, start, end time.Time) (int64, int64, error) {
    var total int64
    var count int64
    type row struct{ T int64; C int64 }
    var res row
    err := r.db.Model(&models.Order{}).
        Select("COALESCE(SUM(delivery_fee),0) as t, COUNT(*) as c").
        Where("rider_id = ? AND status = ? AND delivered_at >= ? AND delivered_at <= ?", riderID, "delivered", start, end).
        Scan(&res).Error
    if err != nil { return 0, 0, err }
    total = res.T
    count = res.C
    return total, count, nil
}

func (r *OrderRepository) DB() *gorm.DB { return r.db }

func (r *OrderRepository) ListByRestaurant(restaurantID uuid.UUID, status *string) ([]models.Order, error) {
    var list []models.Order
    q := r.db.Where("restaurant_id = ?", restaurantID)
    if status != nil && *status != "" {
        q = q.Where("status = ?", *status)
    }
    if err := q.Order("created_at DESC").Find(&list).Error; err != nil { return nil, err }
    return list, nil
}

func (r *OrderRepository) ListByCustomer(customerID uuid.UUID, status *string) ([]models.Order, error) {
    var list []models.Order
    q := r.db.Where("customer_id = ?", customerID)
    if status != nil && *status != "" {
        q = q.Where("status = ?", *status)
    }
    if err := q.Order("created_at DESC").Find(&list).Error; err != nil { return nil, err }
    return list, nil
}

func (r *OrderRepository) ListOrderItems(orderID uuid.UUID) ([]models.OrderItem, error) {
    var items []models.OrderItem
    if err := r.db.Where("order_id = ?", orderID).Find(&items).Error; err != nil { return nil, err }
    return items, nil
}

func (r *OrderRepository) ListOrderItemOptions(orderItemID uuid.UUID) ([]models.OrderItemOption, error) {
    var opts []models.OrderItemOption
    if err := r.db.Where("order_item_id = ?", orderItemID).Find(&opts).Error; err != nil { return nil, err }
    return opts, nil
}
