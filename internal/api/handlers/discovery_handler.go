package handlers

import (
    "net/http"
    "github.com/North-Pixels-Labs/quick-bite/internal/api/middleware"
    dsvc "github.com/North-Pixels-Labs/quick-bite/internal/services/discovery"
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