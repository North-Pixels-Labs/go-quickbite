package discovery

import (
    "context"
    "encoding/json"
    "time"
    "fmt"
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
    list, err := s.restaurantRepo.ListActiveVerifiedByCity(city)
    if err != nil { return nil, err }
    now := time.Now()
    var out []models.Restaurant
    for _, r := range list { if isOpenNow(&r, now) { out = append(out, r) } }
    return out, nil
}

func (s *DiscoveryService) RestaurantsNearMe(ctx context.Context, userID uuid.UUID) ([]models.Restaurant, error) {
    loc, err := s.userRepo.FindDefaultLocation(userID)
    if err != nil { return nil, err }
    list, err := s.restaurantRepo.ListActiveVerifiedByCity(loc.City)
    if err != nil { return nil, err }
    now := time.Now()
    var out []models.Restaurant
    for _, r := range list { if isOpenNow(&r, now) { out = append(out, r) } }
    return out, nil
}

func (s *DiscoveryService) RestaurantRepo() *repositories.RestaurantRepository { return s.restaurantRepo }

type dayRange struct { Open string `json:"open"`; Close string `json:"close"` }
type hours map[string][]dayRange

func isOpenNow(r *models.Restaurant, now time.Time) bool {
    if r.OperatingHours == nil { return true }
    var h hours
    if err := json.Unmarshal([]byte(*r.OperatingHours), &h); err != nil { return true }
    wd := now.Weekday()
    var key string
    switch wd {
    case time.Sunday: key = "sunday"
    case time.Monday: key = "monday"
    case time.Tuesday: key = "tuesday"
    case time.Wednesday: key = "wednesday"
    case time.Thursday: key = "thursday"
    case time.Friday: key = "friday"
    case time.Saturday: key = "saturday"
    }
    ranges := h[key]
    if len(ranges) == 0 { return true }
    hm := func(s string) (int, int) { var h, m int; fmt.Sscanf(s, "%d:%d", &h, &m); return h, m }
    ch := now.Hour()
    cm := now.Minute()
    for _, dr := range ranges {
        oh, om := hm(dr.Open)
        clh, clm := hm(dr.Close)
        if ch > oh || (ch == oh && cm >= om) {
            if ch < clh || (ch == clh && cm <= clm) { return true }
        }
    }
    return false
}