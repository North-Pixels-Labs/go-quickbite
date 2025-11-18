package discovery

import (
    "context"
    "github.com/North-Pixels-Labs/quick-bite/internal/domain/models"
    "github.com/North-Pixels-Labs/quick-bite/internal/domain/repositories"
    "github.com/google/uuid"
)

type DiscoveryService struct {
    userRepo       *repositories.UserRepository
    restaurantRepo *repositories.RestaurantRepository
}

func NewDiscoveryService(userRepo *repositories.UserRepository, restaurantRepo *repositories.RestaurantRepository) *DiscoveryService {
    return &DiscoveryService{userRepo: userRepo, restaurantRepo: restaurantRepo}
}

func (s *DiscoveryService) RestaurantsByCity(ctx context.Context, city string) ([]models.Restaurant, error) {
    return s.restaurantRepo.ListActiveVerifiedByCity(city)
}

func (s *DiscoveryService) RestaurantsNearMe(ctx context.Context, userID uuid.UUID) ([]models.Restaurant, error) {
    loc, err := s.userRepo.FindDefaultLocation(userID)
    if err != nil { return nil, err }
    return s.restaurantRepo.ListActiveVerifiedByCity(loc.City)
}

func (s *DiscoveryService) RestaurantRepo() *repositories.RestaurantRepository { return s.restaurantRepo }