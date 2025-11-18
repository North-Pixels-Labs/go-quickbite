package finance

import (
    "time"
    "github.com/North-Pixels-Labs/quick-bite/internal/domain/models"
    "github.com/North-Pixels-Labs/quick-bite/internal/domain/repositories"
    "github.com/google/uuid"
)

type FinanceService struct {
    ledgerRepo *repositories.LedgerRepository
    restPayoutRepo *repositories.RestaurantPayoutRepository
    riderPayoutRepo *repositories.RiderPayoutRepository
}

func NewFinanceService(ledger *repositories.LedgerRepository, rest *repositories.RestaurantPayoutRepository, rider *repositories.RiderPayoutRepository) *FinanceService {
    return &FinanceService{ledgerRepo: ledger, restPayoutRepo: rest, riderPayoutRepo: rider}
}

func (s *FinanceService) ListPendingRestaurantPayouts() ([]models.RestaurantPayout, error) { return s.restPayoutRepo.ListPending() }
func (s *FinanceService) ListPendingRiderPayouts() ([]models.RiderPayout, error) { return s.riderPayoutRepo.ListPending() }

func (s *FinanceService) ScheduleRestaurantPayout(restaurantID uuid.UUID, amount int64, start, end time.Time) (*models.RestaurantPayout, error) {
    p := &models.RestaurantPayout{RestaurantID: restaurantID, Amount: amount, PeriodStart: start, PeriodEnd: end, Status: "pending", ScheduledAt: time.Now()}
    if err := s.restPayoutRepo.Create(p); err != nil { return nil, err }
    return p, nil
}

func (s *FinanceService) ScheduleRiderPayout(riderID uuid.UUID, amount int64, start, end time.Time) (*models.RiderPayout, error) {
    p := &models.RiderPayout{RiderID: riderID, Amount: amount, PeriodStart: start, PeriodEnd: end, Status: "pending", ScheduledAt: time.Now()}
    if err := s.riderPayoutRepo.Create(p); err != nil { return nil, err }
    return p, nil
}