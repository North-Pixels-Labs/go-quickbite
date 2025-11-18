package admin

import (
    "context"
    "time"
    "github.com/North-Pixels-Labs/quick-bite/internal/config"
    "github.com/North-Pixels-Labs/quick-bite/internal/domain/models"
    "github.com/North-Pixels-Labs/quick-bite/internal/domain/repositories"
    "github.com/google/uuid"
)

type AdminService struct {
    cfg          *config.Config
    restaurantRepo *repositories.RestaurantRepository
    riderRepo      *repositories.RiderRepository
    settingRepo    *repositories.SystemSettingRepository
    actionRepo     *repositories.SuperAdminActionRepository
}

func NewAdminService(
    cfg *config.Config,
    restaurantRepo *repositories.RestaurantRepository,
    riderRepo *repositories.RiderRepository,
    settingRepo *repositories.SystemSettingRepository,
    actionRepo *repositories.SuperAdminActionRepository,
) *AdminService {
    return &AdminService{cfg: cfg, restaurantRepo: restaurantRepo, riderRepo: riderRepo, settingRepo: settingRepo, actionRepo: actionRepo}
}

// Verification queues
func (s *AdminService) ListPendingRestaurants(ctx context.Context) ([]models.Restaurant, error) {
    return s.restaurantRepo.ListByVerification(false)
}

func (s *AdminService) ApproveRestaurant(ctx context.Context, adminID, restaurantID uuid.UUID) (*models.Restaurant, error) {
    rest, err := s.restaurantRepo.FindByID(restaurantID)
    if err != nil { return nil, err }
    now := time.Now()
    rest.IsVerified = true
    rest.VerifiedBy = &adminID
    rest.VerifiedAt = &now
    if err := s.restaurantRepo.Update(rest); err != nil { return nil, err }
    _ = s.actionRepo.Create(&models.SuperAdminAction{
        AdminID: adminID,
        ActionType: "verify_restaurant",
        TargetType: "restaurant",
        TargetID: &restaurantID,
        CreatedAt: time.Now(),
    })
    return rest, nil
}

func (s *AdminService) RejectRestaurant(ctx context.Context, adminID, restaurantID uuid.UUID, reason *string) (*models.Restaurant, error) {
    rest, err := s.restaurantRepo.FindByID(restaurantID)
    if err != nil { return nil, err }
    // Keep IsVerified = false; log rejection reason
    _ = s.actionRepo.Create(&models.SuperAdminAction{
        AdminID: adminID,
        ActionType: "reject_restaurant",
        TargetType: "restaurant",
        TargetID: &restaurantID,
        Details: reason,
        CreatedAt: time.Now(),
    })
    return rest, nil
}

func (s *AdminService) ListPendingRiders(ctx context.Context) ([]models.Rider, error) {
    return s.riderRepo.ListByVerificationStatus("pending")
}

func (s *AdminService) ApproveRider(ctx context.Context, adminID, riderID uuid.UUID) (*models.Rider, error) {
    r, err := s.riderRepo.FindByID(riderID)
    if err != nil { return nil, err }
    now := time.Now()
    r.VerificationStatus = "approved"
    r.VerifiedBy = &adminID
    r.VerifiedAt = &now
    if err := s.riderRepo.Update(r); err != nil { return nil, err }
    _ = s.actionRepo.Create(&models.SuperAdminAction{
        AdminID: adminID,
        ActionType: "verify_rider",
        TargetType: "rider",
        TargetID: &riderID,
        CreatedAt: time.Now(),
    })
    return r, nil
}

func (s *AdminService) RejectRider(ctx context.Context, adminID, riderID uuid.UUID, reason *string) (*models.Rider, error) {
    r, err := s.riderRepo.FindByID(riderID)
    if err != nil { return nil, err }
    r.VerificationStatus = "rejected"
    if err := s.riderRepo.Update(r); err != nil { return nil, err }
    _ = s.actionRepo.Create(&models.SuperAdminAction{
        AdminID: adminID,
        ActionType: "reject_rider",
        TargetType: "rider",
        TargetID: &riderID,
        Details: reason,
        CreatedAt: time.Now(),
    })
    return r, nil
}

// System settings
type UpsertSettingRequest struct {
    Key        string   `json:"key" binding:"required"`
    Value      string   `json:"value" binding:"required"`
    Description *string `json:"description,omitempty"`
    DataType   string   `json:"data_type" binding:"required"`
    IsPublic   bool     `json:"is_public"`
}

func (s *AdminService) ListSystemSettings(ctx context.Context) ([]models.SystemSetting, error) {
    return s.settingRepo.ListAll()
}

func (s *AdminService) UpsertSystemSetting(ctx context.Context, adminID uuid.UUID, req *UpsertSettingRequest) (*models.SystemSetting, error) {
    existing, _ := s.settingRepo.FindByKey(req.Key)
    now := time.Now()
    if existing != nil {
        existing.Value = req.Value
        existing.Description = req.Description
        existing.DataType = req.DataType
        existing.IsPublic = req.IsPublic
        existing.UpdatedBy = adminID
        existing.UpdatedAt = now
        if err := s.settingRepo.Update(existing); err != nil { return nil, err }
        _ = s.actionRepo.Create(&models.SuperAdminAction{
            AdminID: adminID,
            ActionType: "system_config",
            TargetType: "system",
            Details: req.Description,
            CreatedAt: time.Now(),
        })
        return existing, nil
    }
    ss := &models.SystemSetting{
        Key: req.Key,
        Value: req.Value,
        Description: req.Description,
        DataType: req.DataType,
        IsPublic: req.IsPublic,
        UpdatedBy: adminID,
        UpdatedAt: now,
        CreatedAt: now,
    }
    if err := s.settingRepo.Create(ss); err != nil { return nil, err }
    _ = s.actionRepo.Create(&models.SuperAdminAction{
        AdminID: adminID,
        ActionType: "system_config",
        TargetType: "system",
        Details: req.Description,
        CreatedAt: time.Now(),
    })
    return ss, nil
}