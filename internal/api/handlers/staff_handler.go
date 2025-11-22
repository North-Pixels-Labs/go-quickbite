package handlers

import (
    "net/http"
    "github.com/North-Pixels-Labs/quick-bite/internal/api/middleware"
    rsvc "github.com/North-Pixels-Labs/quick-bite/internal/services/restaurant"
    "github.com/North-Pixels-Labs/quick-bite/internal/utils"
    "github.com/gin-gonic/gin"
    "github.com/google/uuid"
)

type StaffHandler struct {
    service *rsvc.RestaurantService
}

func NewStaffHandler(service *rsvc.RestaurantService) *StaffHandler {
    return &StaffHandler{service: service}
}

func (h *StaffHandler) CreateStaff(c *gin.Context) {
    userID, err := middleware.GetUserID(c)
    if err != nil { utils.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized"); return }
    restID, err := uuid.Parse(c.Param("id"))
    if err != nil { utils.ErrorResponse(c, http.StatusBadRequest, "Invalid id"); return }
    var req rsvc.CreateStaffRequest
    if bindErr := c.ShouldBindJSON(&req); bindErr != nil { utils.ErrorResponse(c, http.StatusBadRequest, bindErr.Error()); return }
    staff, err := h.service.CreateStaff(c.Request.Context(), userID, restID, &req)
    if err != nil { utils.ErrorResponse(c, http.StatusForbidden, err.Error()); return }
    utils.SuccessResponse(c, http.StatusCreated, "Staff created", staff)
}

func (h *StaffHandler) UpdateStaff(c *gin.Context) {
    userID, err := middleware.GetUserID(c)
    if err != nil { utils.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized"); return }
    restID, err := uuid.Parse(c.Param("id"))
    if err != nil { utils.ErrorResponse(c, http.StatusBadRequest, "Invalid id"); return }
    staffID, err := uuid.Parse(c.Param("staffId"))
    if err != nil { utils.ErrorResponse(c, http.StatusBadRequest, "Invalid staffId"); return }
    var req rsvc.UpdateStaffRequest
    if bindErr := c.ShouldBindJSON(&req); bindErr != nil { utils.ErrorResponse(c, http.StatusBadRequest, bindErr.Error()); return }
    staff, err := h.service.UpdateStaff(c.Request.Context(), userID, restID, staffID, &req)
    if err != nil { utils.ErrorResponse(c, http.StatusForbidden, err.Error()); return }
    utils.SuccessResponse(c, http.StatusOK, "Staff updated", staff)
}

func (h *StaffHandler) ListStaff(c *gin.Context) {
    restID, err := uuid.Parse(c.Param("id"))
    if err != nil { utils.ErrorResponse(c, http.StatusBadRequest, "Invalid id"); return }
    list, err := h.service.ListStaff(c.Request.Context(), restID)
    if err != nil { utils.ErrorResponse(c, http.StatusInternalServerError, err.Error()); return }
    utils.SuccessResponse(c, http.StatusOK, "Staff", list)
}

func (h *StaffHandler) DeleteStaff(c *gin.Context) {
    userID, err := middleware.GetUserID(c)
    if err != nil { utils.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized"); return }
    restID, err := uuid.Parse(c.Param("id"))
    if err != nil { utils.ErrorResponse(c, http.StatusBadRequest, "Invalid id"); return }
    staffID, err := uuid.Parse(c.Param("staffId"))
    if err != nil { utils.ErrorResponse(c, http.StatusBadRequest, "Invalid staffId"); return }
    if err := h.service.DeleteStaff(c.Request.Context(), userID, restID, staffID); err != nil { utils.ErrorResponse(c, http.StatusForbidden, err.Error()); return }
    utils.SuccessResponse(c, http.StatusOK, "Staff deleted", nil)
}

func (h *StaffHandler) RegisterStaff(c *gin.Context) {
    userID, err := middleware.GetUserID(c)
    if err != nil { utils.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized"); return }
    restID, err := uuid.Parse(c.Param("id"))
    if err != nil { utils.ErrorResponse(c, http.StatusBadRequest, "Invalid id"); return }
    var req rsvc.CreateStaffWithUserRequest
    if bindErr := c.ShouldBindJSON(&req); bindErr != nil { utils.ErrorResponse(c, http.StatusBadRequest, bindErr.Error()); return }
    staff, user, err := h.service.CreateStaffWithUser(c.Request.Context(), userID, restID, &req)
    if err != nil { utils.ErrorResponse(c, http.StatusForbidden, err.Error()); return }
    utils.SuccessResponse(c, http.StatusCreated, "Staff created", gin.H{"staff": staff, "user": user})
}
