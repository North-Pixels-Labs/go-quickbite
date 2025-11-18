package repositories

import (
    "time"
    "github.com/North-Pixels-Labs/quick-bite/internal/domain/models"
    "github.com/google/uuid"
    "gorm.io/gorm"
)

type SummaryAnalyticsRepository struct { db *gorm.DB }

func NewSummaryAnalyticsRepository(db *gorm.DB) *SummaryAnalyticsRepository { return &SummaryAnalyticsRepository{db: db} }

func (r *SummaryAnalyticsRepository) Upsert(sa *models.SummaryAnalytics) error {
    return r.db.Where("period = ? AND start_date = ? AND end_date = ? AND COALESCE(restaurant_id, '00000000-0000-0000-0000-000000000000') = COALESCE(?, COALESCE(restaurant_id, '00000000-0000-0000-0000-000000000000')) AND COALESCE(rider_id, '00000000-0000-0000-0000-000000000000') = COALESCE(?, COALESCE(rider_id, '00000000-0000-0000-0000-000000000000'))", sa.Period, sa.StartDate, sa.EndDate, sa.RestaurantID, sa.RiderID).
        Assign(map[string]interface{}{
            "total_orders": sa.TotalOrders,
            "total_revenue": sa.TotalRevenue,
            "average_order_value": sa.AverageOrderValue,
            "average_delivery_time": sa.AverageDeliveryTime,
            "cancellation_rate": sa.CancellationRate,
        }).
        FirstOrCreate(sa).Error
}

func (r *SummaryAnalyticsRepository) ListPlatform(period string, start, end time.Time) ([]models.SummaryAnalytics, error) {
    var list []models.SummaryAnalytics
    if err := r.db.Where("period = ? AND restaurant_id IS NULL AND rider_id IS NULL AND start_date >= ? AND end_date <= ?", period, start, end).Order("start_date ASC").Find(&list).Error; err != nil { return nil, err }
    return list, nil
}

func (r *SummaryAnalyticsRepository) ListByRestaurant(period string, restaurantID uuid.UUID, start, end time.Time) ([]models.SummaryAnalytics, error) {
    var list []models.SummaryAnalytics
    if err := r.db.Where("period = ? AND restaurant_id = ? AND start_date >= ? AND end_date <= ?", period, restaurantID, start, end).Order("start_date ASC").Find(&list).Error; err != nil { return nil, err }
    return list, nil
}