package rider

import (
    "context"
    "mime/multipart"
    t "time"
    "github.com/North-Pixels-Labs/quick-bite/internal/domain/models"
    "github.com/North-Pixels-Labs/quick-bite/internal/domain/repositories"
    "github.com/North-Pixels-Labs/quick-bite/internal/services/upload"
    "github.com/google/uuid"
    g "gorm.io/gorm"
)

type RiderService struct {
    riderRepo *repositories.RiderRepository
    docRepo   *repositories.RiderDocumentRepository
    reqRepo   *repositories.RiderOrderRequestRepository
    shiftRepo *repositories.RiderShiftRepository
    orderRepo *repositories.OrderRepository
    uploadSvc *upload.UploadService
}

func NewRiderService(riderRepo *repositories.RiderRepository, docRepo *repositories.RiderDocumentRepository, reqRepo *repositories.RiderOrderRequestRepository, shiftRepo *repositories.RiderShiftRepository, orderRepo *repositories.OrderRepository, uploadSvc *upload.UploadService) *RiderService {
    return &RiderService{riderRepo: riderRepo, docRepo: docRepo, reqRepo: reqRepo, shiftRepo: shiftRepo, orderRepo: orderRepo, uploadSvc: uploadSvc}
}

// getOrCreateRider gets an existing rider or creates one if it doesn't exist
func (s *RiderService) getOrCreateRider(userID uuid.UUID) (*models.Rider, error) {
    r, err := s.riderRepo.FindByUserID(userID)
    if err != nil {
        // If rider doesn't exist, create one (for backward compatibility)
        r = &models.Rider{
            UserID:            userID,
            VehicleType:       "motorcycle",
            VerificationStatus: "pending",
        }
        if createErr := s.riderRepo.Create(r); createErr != nil {
            return nil, createErr
        }
    }
    return r, nil
}

func (s *RiderService) GetMe(ctx context.Context, userID uuid.UUID) (*models.Rider, error) {
    return s.getOrCreateRider(userID)
}

func (s *RiderService) SetOnline(ctx context.Context, userID uuid.UUID, online bool) (*models.Rider, error) {
    r, err := s.getOrCreateRider(userID)
    if err != nil { return nil, err }
    r.IsOnline = online
    if !online { r.IsAvailable = false }
    if err := s.riderRepo.Update(r); err != nil { return nil, err }
    return r, nil
}

func (s *RiderService) SetAvailable(ctx context.Context, userID uuid.UUID, available bool) (*models.Rider, error) {
    r, err := s.getOrCreateRider(userID)
    if err != nil { return nil, err }
    r.IsAvailable = available
    if err := s.riderRepo.Update(r); err != nil { return nil, err }
    return r, nil
}

func (s *RiderService) UpdateLocation(ctx context.Context, userID uuid.UUID, lat, lng float64) (*models.Rider, error) {
    r, err := s.getOrCreateRider(userID)
    if err != nil { return nil, err }
    r.CurrentLatitude = &lat
    r.CurrentLongitude = &lng
    if err := s.riderRepo.Update(r); err != nil { return nil, err }
    return r, nil
}

func (s *RiderService) AddDocument(ctx context.Context, userID uuid.UUID, documentType string, file *multipart.FileHeader) (*models.RiderDocument, error) {
    r, err := s.getOrCreateRider(userID)
    if err != nil { return nil, err }

    // Save the file using upload service
    fileURL, err := s.uploadSvc.SaveDocument(file)
    if err != nil { return nil, err }

    doc := &models.RiderDocument{
        RiderID:      r.ID,
        DocumentType: documentType,
        DocumentURL:  fileURL,
    }

    if err := s.docRepo.Create(doc); err != nil { return nil, err }
    return doc, nil
}

func (s *RiderService) ListDocuments(ctx context.Context, userID uuid.UUID) ([]models.RiderDocument, error) {
    r, err := s.getOrCreateRider(userID)
    if err != nil { return nil, err }
    return s.docRepo.ListByRider(r.ID)
}

func (s *RiderService) ListRequests(ctx context.Context, userID uuid.UUID) ([]models.RiderOrderRequest, error) {
    r, err := s.getOrCreateRider(userID)
    if err != nil { return nil, err }
    return s.reqRepo.ListForRider(r.ID)
}

func (s *RiderService) MarkRequestViewed(ctx context.Context, userID, orderID uuid.UUID) error {
    r, err := s.getOrCreateRider(userID)
    if err != nil { return err }
    return s.reqRepo.MarkViewed(orderID, r.ID)
}

func (s *RiderService) DeclineRequest(ctx context.Context, userID, orderID uuid.UUID) error {
    r, err := s.getOrCreateRider(userID)
    if err != nil { return err }
    return s.reqRepo.Decline(orderID, r.ID)
}

func (s *RiderService) ScheduleShift(ctx context.Context, userID uuid.UUID, start t.Time) (*models.RiderShift, error) {
    r, err := s.getOrCreateRider(userID)
    if err != nil { return nil, err }
    sh := &models.RiderShift{RiderID: r.ID, Status: "scheduled", StartTime: start}
    if err := s.shiftRepo.Create(sh); err != nil { return nil, err }
    return sh, nil
}

func (s *RiderService) StartShift(ctx context.Context, userID uuid.UUID, shiftID uuid.UUID) (*models.RiderShift, error) {
    r, err := s.getOrCreateRider(userID)
    if err != nil { return nil, err }
    list, err := s.shiftRepo.ListByRider(r.ID)
    if err != nil { return nil, err }
    var sh *models.RiderShift
    for i := range list { if list[i].ID == shiftID { sh = &list[i]; break } }
    if sh == nil { return nil, g.ErrRecordNotFound }
    sh.Status = "active"
    if err := s.shiftRepo.Update(sh); err != nil { return nil, err }
    return sh, nil
}

func (s *RiderService) EndShift(ctx context.Context, userID uuid.UUID, shiftID uuid.UUID) (*models.RiderShift, error) {
    r, err := s.getOrCreateRider(userID)
    if err != nil { return nil, err }
    list, err := s.shiftRepo.ListByRider(r.ID)
    if err != nil { return nil, err }
    var sh *models.RiderShift
    for i := range list { if list[i].ID == shiftID { sh = &list[i]; break } }
    if sh == nil { return nil, g.ErrRecordNotFound }
    now := t.Now()
    sh.EndTime = &now
    sh.Status = "completed"
    if err := s.shiftRepo.Update(sh); err != nil { return nil, err }
    return sh, nil
}

func (s *RiderService) ListShifts(ctx context.Context, userID uuid.UUID) ([]models.RiderShift, error) {
    r, err := s.getOrCreateRider(userID)
    if err != nil { return nil, err }
    return s.shiftRepo.ListByRider(r.ID)
}

func (s *RiderService) ActiveDeliveries(ctx context.Context, userID uuid.UUID) ([]models.Order, error) {
    r, err := s.getOrCreateRider(userID)
    if err != nil { return nil, err }
    return s.orderRepo.ListActiveByRider(r.ID)
}

func (s *RiderService) EarningsSummaryBetween(ctx context.Context, userID uuid.UUID, start, end t.Time) (int64, int64, error) {
    r, err := s.getOrCreateRider(userID)
    if err != nil { return 0, 0, err }
    return s.orderRepo.SumDeliveryFeeByRiderBetween(r.ID, start, end)
}
