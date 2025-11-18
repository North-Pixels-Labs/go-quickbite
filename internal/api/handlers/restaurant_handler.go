package handlers

import (
    "net/http"
    "strings"
    "github.com/North-Pixels-Labs/quick-bite/internal/api/middleware"
    rsvc "github.com/North-Pixels-Labs/quick-bite/internal/services/restaurant"
    "github.com/North-Pixels-Labs/quick-bite/internal/utils"
    "github.com/gin-gonic/gin"
    "github.com/google/uuid"
)

type RestaurantHandler struct {
    service *rsvc.RestaurantService
}

func NewRestaurantHandler(service *rsvc.RestaurantService) *RestaurantHandler {
    return &RestaurantHandler{service: service}
}

func (h *RestaurantHandler) CreateRestaurant(c *gin.Context) {
    userID, err := middleware.GetUserID(c)
    if err != nil { utils.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized"); return }
    var req rsvc.CreateRestaurantRequest
    if bindErr := c.ShouldBindJSON(&req); bindErr != nil { utils.ErrorResponse(c, http.StatusBadRequest, bindErr.Error()); return }
    rest, err := h.service.CreateRestaurant(c.Request.Context(), userID, &req)
    if err != nil { utils.ErrorResponse(c, http.StatusForbidden, err.Error()); return }
    utils.SuccessResponse(c, http.StatusCreated, "Restaurant created", rest)
}

func (h *RestaurantHandler) UpdateRestaurant(c *gin.Context) {
    userID, err := middleware.GetUserID(c)
    if err != nil { utils.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized"); return }
    idParam := c.Param("id")
    restID, err := uuid.Parse(idParam)
    if err != nil { utils.ErrorResponse(c, http.StatusBadRequest, "Invalid id"); return }
    var req rsvc.UpdateRestaurantRequest
    if bindErr := c.ShouldBindJSON(&req); bindErr != nil { utils.ErrorResponse(c, http.StatusBadRequest, bindErr.Error()); return }
    rest, err := h.service.UpdateRestaurant(c.Request.Context(), userID, restID, &req)
    if err != nil {
        if strings.Contains(err.Error(), "invalid operating_hours") { utils.ErrorResponse(c, http.StatusBadRequest, err.Error()); return }
        utils.ErrorResponse(c, http.StatusForbidden, err.Error()); return
    }
    utils.SuccessResponse(c, http.StatusOK, "Restaurant updated", rest)
}

func (h *RestaurantHandler) GetRestaurant(c *gin.Context) {
    idParam := c.Param("id")
    restID, err := uuid.Parse(idParam)
    if err != nil { utils.ErrorResponse(c, http.StatusBadRequest, "Invalid id"); return }
    rest, err := h.service.RestaurantRepo().FindByID(restID)
    if err != nil { utils.ErrorResponse(c, http.StatusNotFound, "Not found"); return }
    utils.SuccessResponse(c, http.StatusOK, "Restaurant", rest)
}

func (h *RestaurantHandler) ListOwnerRestaurants(c *gin.Context) {
    userID, err := middleware.GetUserID(c)
    if err != nil { utils.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized"); return }
    list, err := h.service.RestaurantRepo().ListByOwner(userID)
    if err != nil { utils.ErrorResponse(c, http.StatusInternalServerError, err.Error()); return }
    utils.SuccessResponse(c, http.StatusOK, "Restaurants", list)
}