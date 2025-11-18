package repositories

import (
    "time"
    "github.com/North-Pixels-Labs/quick-bite/internal/domain/models"
    "github.com/google/uuid"
    "gorm.io/gorm"
)

type OrderAnalyticsRepository struct { db *gorm.DB }

func NewOrderAnalyticsRepository(db *gorm.DB) *OrderAnalyticsRepository { return &OrderAnalyticsRepository{db: db} }

func (r *OrderAnalyticsRepository) Upsert(oa *models.OrderAnalytics) error {
    return r.db.Where("date = ? AND COALESCE(restaurant_id, '00000000-0000-0000-0000-000000000000') = COALESCE(?, COALESCE(restaurant_id, '00000000-0000-0000-0000-000000000000')) AND COALESCE(rider_id, '00000000-0000-0000-0000-000000000000') = COALESCE(?, COALESCE(rider_id, '00000000-0000-0000-0000-000000000000'))", oa.Date, oa.RestaurantID, oa.RiderID).
        Assign(map[string]interface{}{
            "total_orders": oa.TotalOrders,
            "total_revenue": oa.TotalRevenue,
            "average_order_value": oa.AverageOrderValue,
            "average_delivery_time": oa.AverageDeliveryTime,
            "cancellation_rate": oa.CancellationRate,
        }).
        FirstOrCreate(oa).Error
}

func (r *OrderAnalyticsRepository) ListByRestaurantBetween(restaurantID uuid.UUID, start, end time.Time) ([]models.OrderAnalytics, error) {
    var list []models.OrderAnalytics
    if err := r.db.Where("restaurant_id = ? AND date >= ? AND date <= ?", restaurantID, start, end).Order("date ASC").Find(&list).Error; err != nil { return nil, err }
    return list, nil
}

func (r *OrderAnalyticsRepository) ListPlatformBetween(start, end time.Time) ([]models.OrderAnalytics, error) {
    var list []models.OrderAnalytics
    if err := r.db.Where("restaurant_id IS NULL AND rider_id IS NULL AND date >= ? AND date <= ?", start, end).Order("date ASC").Find(&list).Error; err != nil { return nil, err }
    return list, nil
}