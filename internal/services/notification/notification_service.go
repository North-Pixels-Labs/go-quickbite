package notification

import (
    "github.com/North-Pixels-Labs/quick-bite/internal/domain/models"
    "github.com/North-Pixels-Labs/quick-bite/internal/domain/repositories"
    "github.com/google/uuid"
)

type NotificationService struct {
    repo *repositories.NotificationRepository
}

func NewNotificationService(repo *repositories.NotificationRepository) *NotificationService { return &NotificationService{repo: repo} }

func (s *NotificationService) List(userID uuid.UUID, limit int) ([]models.Notification, error) { return s.repo.ListForUser(userID, limit) }

func (s *NotificationService) MarkRead(userID, id uuid.UUID) error { return s.repo.MarkRead(userID, id) }