package handlers

import (
    "net/http"
    "github.com/North-Pixels-Labs/quick-bite/internal/api/middleware"
    adm "github.com/North-Pixels-Labs/quick-bite/internal/services/admin"
    "github.com/North-Pixels-Labs/quick-bite/internal/utils"
    "github.com/gin-gonic/gin"
    "github.com/google/uuid"
)

type AdminHandler struct {
    service *adm.AdminService
}

func NewAdminHandler(service *adm.AdminService) *AdminHandler { return &AdminHandler{service: service} }

// Verification queues
func (h *AdminHandler) ListPendingRestaurants(c *gin.Context) {
    list, err := h.service.ListPendingRestaurants(c.Request.Context())
    if err != nil { utils.ErrorResponse(c, http.StatusInternalServerError, err.Error()); return }
    utils.SuccessResponse(c, http.StatusOK, "Pending restaurants", list)
}

func (h *AdminHandler) ApproveRestaurant(c *gin.Context) {
    adminID, err := middleware.GetUserID(c)
    if err != nil { utils.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized"); return }
    restID, err := uuid.Parse(c.Param("id"))
    if err != nil { utils.ErrorResponse(c, http.StatusBadRequest, "Invalid id"); return }
    rest, err := h.service.ApproveRestaurant(c.Request.Context(), adminID, restID)
    if err != nil { utils.ErrorResponse(c, http.StatusInternalServerError, err.Error()); return }
    utils.SuccessResponse(c, http.StatusOK, "Restaurant approved", rest)
}

type rejectRequest struct { Reason *string `json:"reason"` }

func (h *AdminHandler) RejectRestaurant(c *gin.Context) {
    adminID, err := middleware.GetUserID(c)
    if err != nil { utils.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized"); return }
    restID, err := uuid.Parse(c.Param("id"))
    if err != nil { utils.ErrorResponse(c, http.StatusBadRequest, "Invalid id"); return }
    var req rejectRequest
    _ = c.ShouldBindJSON(&req)
    rest, err := h.service.RejectRestaurant(c.Request.Context(), adminID, restID, req.Reason)
    if err != nil { utils.ErrorResponse(c, http.StatusInternalServerError, err.Error()); return }
    utils.SuccessResponse(c, http.StatusOK, "Restaurant rejected", rest)
}

func (h *AdminHandler) ListPendingRiders(c *gin.Context) {
    list, err := h.service.ListPendingRiders(c.Request.Context())
    if err != nil { utils.ErrorResponse(c, http.StatusInternalServerError, err.Error()); return }
    utils.SuccessResponse(c, http.StatusOK, "Pending riders", list)
}

func (h *AdminHandler) ApproveRider(c *gin.Context) {
    adminID, err := middleware.GetUserID(c)
    if err != nil { utils.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized"); return }
    riderID, err := uuid.Parse(c.Param("id"))
    if err != nil { utils.ErrorResponse(c, http.StatusBadRequest, "Invalid id"); return }
    r, err := h.service.ApproveRider(c.Request.Context(), adminID, riderID)
    if err != nil { utils.ErrorResponse(c, http.StatusInternalServerError, err.Error()); return }
    utils.SuccessResponse(c, http.StatusOK, "Rider approved", r)
}

func (h *AdminHandler) RejectRider(c *gin.Context) {
    adminID, err := middleware.GetUserID(c)
    if err != nil { utils.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized"); return }
    riderID, err := uuid.Parse(c.Param("id"))
    if err != nil { utils.ErrorResponse(c, http.StatusBadRequest, "Invalid id"); return }
    var req rejectRequest
    _ = c.ShouldBindJSON(&req)
    r, err := h.service.RejectRider(c.Request.Context(), adminID, riderID, req.Reason)
    if err != nil { utils.ErrorResponse(c, http.StatusInternalServerError, err.Error()); return }
    utils.SuccessResponse(c, http.StatusOK, "Rider rejected", r)
}

// System settings
func (h *AdminHandler) ListSystemSettings(c *gin.Context) {
    list, err := h.service.ListSystemSettings(c.Request.Context())
    if err != nil { utils.ErrorResponse(c, http.StatusInternalServerError, err.Error()); return }
    utils.SuccessResponse(c, http.StatusOK, "System settings", list)
}

func (h *AdminHandler) UpsertSystemSetting(c *gin.Context) {
    adminID, err := middleware.GetUserID(c)
    if err != nil { utils.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized"); return }
    var req adm.UpsertSettingRequest
    if bindErr := c.ShouldBindJSON(&req); bindErr != nil { utils.ErrorResponse(c, http.StatusBadRequest, bindErr.Error()); return }
    ss, err := h.service.UpsertSystemSetting(c.Request.Context(), adminID, &req)
    if err != nil { utils.ErrorResponse(c, http.StatusInternalServerError, err.Error()); return }
    utils.SuccessResponse(c, http.StatusOK, "System setting upserted", ss)
}