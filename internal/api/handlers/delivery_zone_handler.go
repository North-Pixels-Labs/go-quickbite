package handlers

import (
    "net/http"
    "github.com/North-Pixels-Labs/quick-bite/internal/api/middleware"
    rsvc "github.com/North-Pixels-Labs/quick-bite/internal/services/restaurant"
    "github.com/North-Pixels-Labs/quick-bite/internal/utils"
    "github.com/gin-gonic/gin"
    "github.com/google/uuid"
)

type DeliveryZoneHandler struct {
    service *rsvc.RestaurantService
}

func NewDeliveryZoneHandler(service *rsvc.RestaurantService) *DeliveryZoneHandler {
    return &DeliveryZoneHandler{service: service}
}

func (h *DeliveryZoneHandler) CreateZone(c *gin.Context) {
    userID, err := middleware.GetUserID(c)
    if err != nil { utils.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized"); return }
    restID, err := uuid.Parse(c.Param("id"))
    if err != nil { utils.ErrorResponse(c, http.StatusBadRequest, "Invalid id"); return }
    var req rsvc.UpsertZoneRequest
    if bindErr := c.ShouldBindJSON(&req); bindErr != nil { utils.ErrorResponse(c, http.StatusBadRequest, bindErr.Error()); return }
    zone, err := h.service.CreateZone(c.Request.Context(), userID, restID, &req)
    if err != nil { utils.ErrorResponse(c, http.StatusForbidden, err.Error()); return }
    utils.SuccessResponse(c, http.StatusCreated, "Zone created", zone)
}

func (h *DeliveryZoneHandler) UpdateZone(c *gin.Context) {
    userID, err := middleware.GetUserID(c)
    if err != nil { utils.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized"); return }
    restID, err := uuid.Parse(c.Param("id"))
    if err != nil { utils.ErrorResponse(c, http.StatusBadRequest, "Invalid id"); return }
    zoneID, err := uuid.Parse(c.Param("zoneId"))
    if err != nil { utils.ErrorResponse(c, http.StatusBadRequest, "Invalid zoneId"); return }
    var req rsvc.UpsertZoneRequest
    if bindErr := c.ShouldBindJSON(&req); bindErr != nil { utils.ErrorResponse(c, http.StatusBadRequest, bindErr.Error()); return }
    zone, err := h.service.UpdateZone(c.Request.Context(), userID, restID, zoneID, &req)
    if err != nil { utils.ErrorResponse(c, http.StatusForbidden, err.Error()); return }
    utils.SuccessResponse(c, http.StatusOK, "Zone updated", zone)
}

func (h *DeliveryZoneHandler) ListZones(c *gin.Context) {
    restID, err := uuid.Parse(c.Param("id"))
    if err != nil { utils.ErrorResponse(c, http.StatusBadRequest, "Invalid id"); return }
    list, err := h.service.ListZones(c.Request.Context(), restID)
    if err != nil { utils.ErrorResponse(c, http.StatusInternalServerError, err.Error()); return }
    utils.SuccessResponse(c, http.StatusOK, "Zones", list)
}