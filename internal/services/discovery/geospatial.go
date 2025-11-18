package discovery

import (
    "context"
    "sort"
    "github.com/North-Pixels-Labs/quick-bite/internal/domain/models"
    "github.com/North-Pixels-Labs/quick-bite/internal/domain/repositories"
    "github.com/North-Pixels-Labs/quick-bite/internal/utils"
)

type NearbyResult struct {
    Restaurant models.Restaurant
    DistanceKm float64
}

func RestaurantsNearby(ctx context.Context, repo *repositories.RestaurantRepository, lat, lng, radiusKm float64) ([]NearbyResult, error) {
    rests, err := repo.ListActiveVerifiedWithAddress()
    if err != nil { return nil, err }
    var out []NearbyResult
    for _, r := range rests {
        if r.Address.Latitude == nil || r.Address.Longitude == nil { continue }
        d := utils.HaversineDistanceKm(lat, lng, *r.Address.Latitude, *r.Address.Longitude)
        if d <= radiusKm {
            out = append(out, NearbyResult{Restaurant: r, DistanceKm: d})
        }
    }
    sort.Slice(out, func(i, j int) bool { return out[i].DistanceKm < out[j].DistanceKm })
    return out, nil
}