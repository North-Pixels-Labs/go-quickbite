package handlers

import (
    "fmt"
    "net/http"
    "github.com/North-Pixels-Labs/quick-bite/internal/api/middleware"
    dsvc "github.com/North-Pixels-Labs/quick-bite/internal/services/discovery"
    "github.com/North-Pixels-Labs/quick-bite/internal/services/discovery"
    "github.com/North-Pixels-Labs/quick-bite/internal/utils"
    "github.com/gin-gonic/gin"
)

type DiscoveryHandler struct {
    service *dsvc.DiscoveryService
}

func NewDiscoveryHandler(service *dsvc.DiscoveryService) *DiscoveryHandler {
    return &DiscoveryHandler{service: service}
}

func (h *DiscoveryHandler) RestaurantsByCity(c *gin.Context) {
    city := c.Query("city")
    if city == "" { utils.ErrorResponse(c, http.StatusBadRequest, "city required"); return }
    list, err := h.service.RestaurantsByCity(c.Request.Context(), city)
    if err != nil { utils.ErrorResponse(c, http.StatusInternalServerError, err.Error()); return }
    utils.SuccessResponse(c, http.StatusOK, "Restaurants", list)
}

func (h *DiscoveryHandler) RestaurantsNearMe(c *gin.Context) {
    userID, err := middleware.GetUserID(c)
    if err != nil { utils.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized"); return }
    list, err := h.service.RestaurantsNearMe(c.Request.Context(), userID)
    if err != nil { utils.ErrorResponse(c, http.StatusInternalServerError, err.Error()); return }
    utils.SuccessResponse(c, http.StatusOK, "Restaurants", list)
}

func (h *DiscoveryHandler) RestaurantsNearby(c *gin.Context) {
    latStr := c.Query("lat")
    lngStr := c.Query("lng")
    radiusStr := c.Query("radius_km")
    if latStr == "" || lngStr == "" || radiusStr == "" { utils.ErrorResponse(c, http.StatusBadRequest, "lat,lng,radius_km required"); return }
    var lat, lng, radius float64
    if _, err := fmt.Sscanf(latStr, "%f", &lat); err != nil { utils.ErrorResponse(c, http.StatusBadRequest, "invalid lat"); return }
    if _, err := fmt.Sscanf(lngStr, "%f", &lng); err != nil { utils.ErrorResponse(c, http.StatusBadRequest, "invalid lng"); return }
    if _, err := fmt.Sscanf(radiusStr, "%f", &radius); err != nil { utils.ErrorResponse(c, http.StatusBadRequest, "invalid radius_km"); return }
    res, err := discovery.RestaurantsNearby(c.Request.Context(), h.service.RestaurantRepo(), lat, lng, radius)
    if err != nil { utils.ErrorResponse(c, http.StatusInternalServerError, err.Error()); return }
    utils.SuccessResponse(c, http.StatusOK, "Nearby restaurants", res)
}