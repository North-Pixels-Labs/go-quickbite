package handlers

import (
    "net/http"
    "github.com/North-Pixels-Labs/quick-bite/internal/api/middleware"
    "github.com/North-Pixels-Labs/quick-bite/internal/domain/models"
    rsvc "github.com/North-Pixels-Labs/quick-bite/internal/services/rider"
    "github.com/North-Pixels-Labs/quick-bite/internal/utils"
    "github.com/gin-gonic/gin"
    "github.com/google/uuid"
)

type RiderHandler struct { service *rsvc.RiderService }

func NewRiderHandler(service *rsvc.RiderService) *RiderHandler { return &RiderHandler{service: service} }

func (h *RiderHandler) Me(c *gin.Context) {
    uid, err := middleware.GetUserID(c)
    if err != nil { utils.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized"); return }
    r, err := h.service.GetMe(c.Request.Context(), uid)
    if err != nil { utils.ErrorResponse(c, http.StatusNotFound, "Not found"); return }
    utils.SuccessResponse(c, http.StatusOK, "Rider", r)
}

func (h *RiderHandler) SetOnline(c *gin.Context) {
    uid, err := middleware.GetUserID(c)
    if err != nil { utils.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized"); return }
    var req struct{ Online bool `json:"online"` }
    if err := c.ShouldBindJSON(&req); err != nil { utils.ErrorResponse(c, http.StatusBadRequest, err.Error()); return }
    r, err := h.service.SetOnline(c.Request.Context(), uid, req.Online)
    if err != nil { utils.ErrorResponse(c, http.StatusBadRequest, err.Error()); return }
    utils.SuccessResponse(c, http.StatusOK, "Updated", r)
}

func (h *RiderHandler) SetAvailable(c *gin.Context) {
    uid, err := middleware.GetUserID(c)
    if err != nil { utils.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized"); return }
    var req struct{ Available bool `json:"available"` }
    if err := c.ShouldBindJSON(&req); err != nil { utils.ErrorResponse(c, http.StatusBadRequest, err.Error()); return }
    r, err := h.service.SetAvailable(c.Request.Context(), uid, req.Available)
    if err != nil { utils.ErrorResponse(c, http.StatusBadRequest, err.Error()); return }
    utils.SuccessResponse(c, http.StatusOK, "Updated", r)
}

func (h *RiderHandler) UpdateLocation(c *gin.Context) {
    uid, err := middleware.GetUserID(c)
    if err != nil { utils.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized"); return }
    var req struct{ Latitude float64 `json:"latitude"`; Longitude float64 `json:"longitude"` }
    if err := c.ShouldBindJSON(&req); err != nil { utils.ErrorResponse(c, http.StatusBadRequest, err.Error()); return }
    r, err := h.service.UpdateLocation(c.Request.Context(), uid, req.Latitude, req.Longitude)
    if err != nil { utils.ErrorResponse(c, http.StatusBadRequest, err.Error()); return }
    utils.SuccessResponse(c, http.StatusOK, "Updated", r)
}

func (h *RiderHandler) AddDocument(c *gin.Context) {
    uid, err := middleware.GetUserID(c)
    if err != nil { utils.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized"); return }
    var doc models.RiderDocument
    if err := c.ShouldBindJSON(&doc); err != nil { utils.ErrorResponse(c, http.StatusBadRequest, err.Error()); return }
    d, err := h.service.AddDocument(c.Request.Context(), uid, &doc)
    if err != nil { utils.ErrorResponse(c, http.StatusBadRequest, err.Error()); return }
    utils.SuccessResponse(c, http.StatusCreated, "Document added", d)
}

func (h *RiderHandler) ListDocuments(c *gin.Context) {
    uid, err := middleware.GetUserID(c)
    if err != nil { utils.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized"); return }
    list, err := h.service.ListDocuments(c.Request.Context(), uid)
    if err != nil { utils.ErrorResponse(c, http.StatusInternalServerError, err.Error()); return }
    utils.SuccessResponse(c, http.StatusOK, "Documents", list)
}

func (h *RiderHandler) ListRequests(c *gin.Context) {
    uid, err := middleware.GetUserID(c)
    if err != nil { utils.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized"); return }
    list, err := h.service.ListRequests(c.Request.Context(), uid)
    if err != nil { utils.ErrorResponse(c, http.StatusInternalServerError, err.Error()); return }
    utils.SuccessResponse(c, http.StatusOK, "Requests", list)
}

func (h *RiderHandler) MarkRequestViewed(c *gin.Context) {
    uid, err := middleware.GetUserID(c)
    if err != nil { utils.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized"); return }
    oid, err := uuid.Parse(c.Param("id"))
    if err != nil { utils.ErrorResponse(c, http.StatusBadRequest, "Invalid id"); return }
    if err := h.service.MarkRequestViewed(c.Request.Context(), uid, oid); err != nil { utils.ErrorResponse(c, http.StatusBadRequest, err.Error()); return }
    utils.SuccessResponse(c, http.StatusOK, "Viewed", nil)
}

func (h *RiderHandler) DeclineRequest(c *gin.Context) {
    uid, err := middleware.GetUserID(c)
    if err != nil { utils.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized"); return }
    oid, err := uuid.Parse(c.Param("id"))
    if err != nil { utils.ErrorResponse(c, http.StatusBadRequest, "Invalid id"); return }
    if err := h.service.DeclineRequest(c.Request.Context(), uid, oid); err != nil { utils.ErrorResponse(c, http.StatusBadRequest, err.Error()); return }
    utils.SuccessResponse(c, http.StatusOK, "Declined", nil)
}