package handlers

import (
    "net/http"
    "github.com/North-Pixels-Labs/quick-bite/internal/api/middleware"
    rsvc "github.com/North-Pixels-Labs/quick-bite/internal/services/restaurant"
    "github.com/North-Pixels-Labs/quick-bite/internal/utils"
    "github.com/gin-gonic/gin"
    "github.com/google/uuid"
)

type MenuOptionHandler struct {
    service *rsvc.RestaurantService
}

func NewMenuOptionHandler(service *rsvc.RestaurantService) *MenuOptionHandler {
    return &MenuOptionHandler{service: service}
}

func (h *MenuOptionHandler) CreateOption(c *gin.Context) {
    userID, err := middleware.GetUserID(c)
    if err != nil { utils.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized"); return }
    restID, err := uuid.Parse(c.Param("id"))
    if err != nil { utils.ErrorResponse(c, http.StatusBadRequest, "Invalid id"); return }
    itemID, err := uuid.Parse(c.Param("itemId"))
    if err != nil { utils.ErrorResponse(c, http.StatusBadRequest, "Invalid itemId"); return }
    var req rsvc.CreateOptionRequest
    if bindErr := c.ShouldBindJSON(&req); bindErr != nil { utils.ErrorResponse(c, http.StatusBadRequest, bindErr.Error()); return }
    opt, err := h.service.CreateOption(c.Request.Context(), userID, restID, itemID, &req)
    if err != nil { utils.ErrorResponse(c, http.StatusForbidden, err.Error()); return }
    utils.SuccessResponse(c, http.StatusCreated, "Option created", opt)
}

func (h *MenuOptionHandler) ListOptions(c *gin.Context) {
    itemID, err := uuid.Parse(c.Param("itemId"))
    if err != nil { utils.ErrorResponse(c, http.StatusBadRequest, "Invalid itemId"); return }
    list, err := h.service.ListOptions(c.Request.Context(), itemID)
    if err != nil { utils.ErrorResponse(c, http.StatusInternalServerError, err.Error()); return }
    utils.SuccessResponse(c, http.StatusOK, "Options", list)
}

func (h *MenuOptionHandler) CreateOptionValue(c *gin.Context) {
    userID, err := middleware.GetUserID(c)
    if err != nil { utils.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized"); return }
    restID, err := uuid.Parse(c.Param("id"))
    if err != nil { utils.ErrorResponse(c, http.StatusBadRequest, "Invalid id"); return }
    optionID, err := uuid.Parse(c.Param("optionId"))
    if err != nil { utils.ErrorResponse(c, http.StatusBadRequest, "Invalid optionId"); return }
    var req rsvc.CreateOptionValueRequest
    if bindErr := c.ShouldBindJSON(&req); bindErr != nil { utils.ErrorResponse(c, http.StatusBadRequest, bindErr.Error()); return }
    val, err := h.service.CreateOptionValue(c.Request.Context(), userID, restID, optionID, &req)
    if err != nil { utils.ErrorResponse(c, http.StatusForbidden, err.Error()); return }
    utils.SuccessResponse(c, http.StatusCreated, "Option value created", val)
}

func (h *MenuOptionHandler) ListOptionValues(c *gin.Context) {
    optionID, err := uuid.Parse(c.Param("optionId"))
    if err != nil { utils.ErrorResponse(c, http.StatusBadRequest, "Invalid optionId"); return }
    list, err := h.service.ListOptionValues(c.Request.Context(), optionID)
    if err != nil { utils.ErrorResponse(c, http.StatusInternalServerError, err.Error()); return }
    utils.SuccessResponse(c, http.StatusOK, "Option values", list)
}