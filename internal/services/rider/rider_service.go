package rider

import (
    "context"
    "github.com/North-Pixels-Labs/quick-bite/internal/domain/models"
    "github.com/North-Pixels-Labs/quick-bite/internal/domain/repositories"
    "github.com/google/uuid"
)

type RiderService struct {
    riderRepo *repositories.RiderRepository
    docRepo   *repositories.RiderDocumentRepository
    reqRepo   *repositories.RiderOrderRequestRepository
}

func NewRiderService(riderRepo *repositories.RiderRepository, docRepo *repositories.RiderDocumentRepository, reqRepo *repositories.RiderOrderRequestRepository) *RiderService {
    return &RiderService{riderRepo: riderRepo, docRepo: docRepo, reqRepo: reqRepo}
}

func (s *RiderService) GetMe(ctx context.Context, userID uuid.UUID) (*models.Rider, error) {
    return s.riderRepo.FindByUserID(userID)
}

func (s *RiderService) SetOnline(ctx context.Context, userID uuid.UUID, online bool) (*models.Rider, error) {
    r, err := s.riderRepo.FindByUserID(userID)
    if err != nil { return nil, err }
    r.IsOnline = online
    if !online { r.IsAvailable = false }
    if err := s.riderRepo.Update(r); err != nil { return nil, err }
    return r, nil
}

func (s *RiderService) SetAvailable(ctx context.Context, userID uuid.UUID, available bool) (*models.Rider, error) {
    r, err := s.riderRepo.FindByUserID(userID)
    if err != nil { return nil, err }
    r.IsAvailable = available
    if err := s.riderRepo.Update(r); err != nil { return nil, err }
    return r, nil
}

func (s *RiderService) UpdateLocation(ctx context.Context, userID uuid.UUID, lat, lng float64) (*models.Rider, error) {
    r, err := s.riderRepo.FindByUserID(userID)
    if err != nil { return nil, err }
    r.CurrentLatitude = &lat
    r.CurrentLongitude = &lng
    if err := s.riderRepo.Update(r); err != nil { return nil, err }
    return r, nil
}

func (s *RiderService) AddDocument(ctx context.Context, userID uuid.UUID, doc *models.RiderDocument) (*models.RiderDocument, error) {
    r, err := s.riderRepo.FindByUserID(userID)
    if err != nil { return nil, err }
    doc.RiderID = r.ID
    if err := s.docRepo.Create(doc); err != nil { return nil, err }
    return doc, nil
}

func (s *RiderService) ListDocuments(ctx context.Context, userID uuid.UUID) ([]models.RiderDocument, error) {
    r, err := s.riderRepo.FindByUserID(userID)
    if err != nil { return nil, err }
    return s.docRepo.ListByRider(r.ID)
}

func (s *RiderService) ListRequests(ctx context.Context, userID uuid.UUID) ([]models.RiderOrderRequest, error) {
    r, err := s.riderRepo.FindByUserID(userID)
    if err != nil { return nil, err }
    return s.reqRepo.ListForRider(r.ID)
}

func (s *RiderService) MarkRequestViewed(ctx context.Context, userID, orderID uuid.UUID) error {
    r, err := s.riderRepo.FindByUserID(userID)
    if err != nil { return err }
    return s.reqRepo.MarkViewed(orderID, r.ID)
}

func (s *RiderService) DeclineRequest(ctx context.Context, userID, orderID uuid.UUID) error {
    r, err := s.riderRepo.FindByUserID(userID)
    if err != nil { return err }
    return s.reqRepo.Decline(orderID, r.ID)
}