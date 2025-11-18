package analytics

import (
    "time"
    "github.com/North-Pixels-Labs/quick-bite/internal/domain/models"
    "github.com/North-Pixels-Labs/quick-bite/internal/domain/repositories"
    "github.com/google/uuid"
)

type AnalyticsService struct {
    orderRepo *repositories.OrderRepository
    oaRepo    *repositories.OrderAnalyticsRepository
    restaurantRepo *repositories.RestaurantRepository
    saRepo    *repositories.SummaryAnalyticsRepository
}

func NewAnalyticsService(orderRepo *repositories.OrderRepository, oaRepo *repositories.OrderAnalyticsRepository, restaurantRepo *repositories.RestaurantRepository, saRepo *repositories.SummaryAnalyticsRepository) *AnalyticsService {
    return &AnalyticsService{orderRepo: orderRepo, oaRepo: oaRepo, restaurantRepo: restaurantRepo, saRepo: saRepo}
}

func dayBounds(d time.Time) (time.Time, time.Time) {
    start := time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, d.Location())
    end := start.AddDate(0, 0, 1).Add(-time.Nanosecond)
    return start, end
}

func (s *AnalyticsService) AggregatePlatformDaily(d time.Time) (*models.OrderAnalytics, error) {
    start, end := dayBounds(d)
    // total orders created that day
    var totalOrders int64
    if err := s.orderRepo.DB().Model(&models.Order{}).Where("created_at >= ? AND created_at <= ?", start, end).Count(&totalOrders).Error; err != nil { return nil, err }
    // delivered revenue and count
    type row struct{ T int64; C int64 }
    var res row
    if err := s.orderRepo.DB().Model(&models.Order{}).Select("COALESCE(SUM(total_amount),0) as t, COUNT(*) as c").Where("status = ? AND delivered_at >= ? AND delivered_at <= ?", "delivered", start, end).Scan(&res).Error; err != nil { return nil, err }
    // cancellation rate
    var canc int64
    _ = s.orderRepo.DB().Model(&models.Order{}).Where("status = ? AND updated_at >= ? AND updated_at <= ?", "cancelled", start, end).Count(&canc)
    // average delivery time (minutes)
    type drow struct{ M float64 }
    var dres drow
    _ = s.orderRepo.DB().Model(&models.Order{}).Select("AVG(EXTRACT(EPOCH FROM delivered_at - picked_up_at)/60.0) as m").Where("status = ? AND delivered_at IS NOT NULL AND picked_up_at IS NOT NULL AND delivered_at >= ? AND delivered_at <= ?", "delivered", start, end).Scan(&dres)

    oa := &models.OrderAnalytics{Date: start, TotalOrders: int(totalOrders), TotalRevenue: res.T, AverageDeliveryTime: int(dres.M)}
    if res.C > 0 { oa.AverageOrderValue = res.T / int64(res.C) }
    if totalOrders > 0 { oa.CancellationRate = float64(canc) / float64(totalOrders) }
    if err := s.oaRepo.Upsert(oa); err != nil { return nil, err }
    return oa, nil
}

func (s *AnalyticsService) AggregateRestaurantDaily(d time.Time, restaurantID uuid.UUID) (*models.OrderAnalytics, error) {
    start, end := dayBounds(d)
    var totalOrders int64
    if err := s.orderRepo.DB().Model(&models.Order{}).Where("restaurant_id = ? AND created_at >= ? AND created_at <= ?", restaurantID, start, end).Count(&totalOrders).Error; err != nil { return nil, err }
    type row struct{ T int64; C int64 }
    var res row
    if err := s.orderRepo.DB().Model(&models.Order{}).Select("COALESCE(SUM(total_amount),0) as t, COUNT(*) as c").Where("restaurant_id = ? AND status = ? AND delivered_at >= ? AND delivered_at <= ?", restaurantID, "delivered", start, end).Scan(&res).Error; err != nil { return nil, err }
    var canc int64
    _ = s.orderRepo.DB().Model(&models.Order{}).Where("restaurant_id = ? AND status = ? AND updated_at >= ? AND updated_at <= ?", restaurantID, "cancelled", start, end).Count(&canc)
    type drow struct{ M float64 }
    var dres drow
    _ = s.orderRepo.DB().Model(&models.Order{}).Select("AVG(EXTRACT(EPOCH FROM delivered_at - picked_up_at)/60.0) as m").Where("restaurant_id = ? AND status = ? AND delivered_at IS NOT NULL AND picked_up_at IS NOT NULL AND delivered_at >= ? AND delivered_at <= ?", restaurantID, "delivered", start, end).Scan(&dres)
    oa := &models.OrderAnalytics{Date: start, RestaurantID: &restaurantID, TotalOrders: int(totalOrders), TotalRevenue: res.T, AverageDeliveryTime: int(dres.M)}
    if res.C > 0 { oa.AverageOrderValue = res.T / int64(res.C) }
    if totalOrders > 0 { oa.CancellationRate = float64(canc) / float64(totalOrders) }
    if err := s.oaRepo.Upsert(oa); err != nil { return nil, err }
    return oa, nil
}

func (s *AnalyticsService) ListRestaurantBetween(restaurantID uuid.UUID, start, end time.Time) ([]models.OrderAnalytics, error) {
    return s.oaRepo.ListByRestaurantBetween(restaurantID, start, end)
}

func (s *AnalyticsService) ListPlatformBetween(start, end time.Time) ([]models.OrderAnalytics, error) { return s.oaRepo.ListPlatformBetween(start, end) }

func (s *AnalyticsService) AggregatePlatformRange(period string, start, end time.Time) (*models.SummaryAnalytics, error) {
    var totalOrders int64
    if err := s.orderRepo.DB().Model(&models.Order{}).Where("created_at >= ? AND created_at <= ?", start, end).Count(&totalOrders).Error; err != nil { return nil, err }
    type row struct{ T int64; C int64 }
    var res row
    if err := s.orderRepo.DB().Model(&models.Order{}).Select("COALESCE(SUM(total_amount),0) as t, COUNT(*) as c").Where("status = ? AND delivered_at >= ? AND delivered_at <= ?", "delivered", start, end).Scan(&res).Error; err != nil { return nil, err }
    var canc int64
    _ = s.orderRepo.DB().Model(&models.Order{}).Where("status = ? AND updated_at >= ? AND updated_at <= ?", "cancelled", start, end).Count(&canc)
    type drow struct{ M float64 }
    var dres drow
    _ = s.orderRepo.DB().Model(&models.Order{}).Select("AVG(EXTRACT(EPOCH FROM delivered_at - picked_up_at)/60.0) as m").Where("status = ? AND delivered_at IS NOT NULL AND picked_up_at IS NOT NULL AND delivered_at >= ? AND delivered_at <= ?", "delivered", start, end).Scan(&dres)
    sa := &models.SummaryAnalytics{Period: period, StartDate: start, EndDate: end, TotalOrders: int(totalOrders), TotalRevenue: res.T, AverageDeliveryTime: int(dres.M)}
    if res.C > 0 { sa.AverageOrderValue = res.T / int64(res.C) }
    if totalOrders > 0 { sa.CancellationRate = float64(canc) / float64(totalOrders) }
    if err := s.saRepo.Upsert(sa); err != nil { return nil, err }
    return sa, nil
}

func (s *AnalyticsService) AggregateRestaurantRange(period string, start, end time.Time, restaurantID uuid.UUID) (*models.SummaryAnalytics, error) {
    var totalOrders int64
    if err := s.orderRepo.DB().Model(&models.Order{}).Where("restaurant_id = ? AND created_at >= ? AND created_at <= ?", restaurantID, start, end).Count(&totalOrders).Error; err != nil { return nil, err }
    type row struct{ T int64; C int64 }
    var res row
    if err := s.orderRepo.DB().Model(&models.Order{}).Select("COALESCE(SUM(total_amount),0) as t, COUNT(*) as c").Where("restaurant_id = ? AND status = ? AND delivered_at >= ? AND delivered_at <= ?", restaurantID, "delivered", start, end).Scan(&res).Error; err != nil { return nil, err }
    var canc int64
    _ = s.orderRepo.DB().Model(&models.Order{}).Where("restaurant_id = ? AND status = ? AND updated_at >= ? AND updated_at <= ?", restaurantID, "cancelled", start, end).Count(&canc)
    type drow struct{ M float64 }
    var dres drow
    _ = s.orderRepo.DB().Model(&models.Order{}).Select("AVG(EXTRACT(EPOCH FROM delivered_at - picked_up_at)/60.0) as m").Where("restaurant_id = ? AND status = ? AND delivered_at IS NOT NULL AND picked_up_at IS NOT NULL AND delivered_at >= ? AND delivered_at <= ?", restaurantID, "delivered", start, end).Scan(&dres)
    sa := &models.SummaryAnalytics{Period: period, StartDate: start, EndDate: end, RestaurantID: &restaurantID, TotalOrders: int(totalOrders), TotalRevenue: res.T, AverageDeliveryTime: int(dres.M)}
    if res.C > 0 { sa.AverageOrderValue = res.T / int64(res.C) }
    if totalOrders > 0 { sa.CancellationRate = float64(canc) / float64(totalOrders) }
    if err := s.saRepo.Upsert(sa); err != nil { return nil, err }
    return sa, nil
}

func (s *AnalyticsService) ListPlatformSummary(period string, start, end time.Time) ([]models.SummaryAnalytics, error) {
    return s.saRepo.ListPlatform(period, start, end)
}

func (s *AnalyticsService) ListRestaurantSummary(period string, restaurantID uuid.UUID, start, end time.Time) ([]models.SummaryAnalytics, error) {
    return s.saRepo.ListByRestaurant(period, restaurantID, start, end)
}