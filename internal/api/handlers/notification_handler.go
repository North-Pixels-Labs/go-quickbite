package handlers

import (
    "net/http"
    "strconv"
    "github.com/North-Pixels-Labs/quick-bite/internal/api/middleware"
    nsvc "github.com/North-Pixels-Labs/quick-bite/internal/services/notification"
    "github.com/North-Pixels-Labs/quick-bite/internal/utils"
    "github.com/gin-gonic/gin"
    "github.com/google/uuid"
)

type NotificationHandler struct { service *nsvc.NotificationService }

func NewNotificationHandler(service *nsvc.NotificationService) *NotificationHandler { return &NotificationHandler{service: service} }

func (h *NotificationHandler) List(c *gin.Context) {
    userID, err := middleware.GetUserID(c)
    if err != nil { utils.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized"); return }
    limit := 0
    if l := c.Query("limit"); l != "" { if v, e := strconv.Atoi(l); e == nil { limit = v } }
    ns, err := h.service.List(userID, limit)
    if err != nil { utils.ErrorResponse(c, http.StatusInternalServerError, err.Error()); return }
    utils.SuccessResponse(c, http.StatusOK, "Notifications", ns)
}

func (h *NotificationHandler) MarkRead(c *gin.Context) {
    userID, err := middleware.GetUserID(c)
    if err != nil { utils.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized"); return }
    id, err := uuid.Parse(c.Param("id"))
    if err != nil { utils.ErrorResponse(c, http.StatusBadRequest, "Invalid id"); return }
    if err := h.service.MarkRead(userID, id); err != nil { utils.ErrorResponse(c, http.StatusBadRequest, err.Error()); return }
    utils.SuccessResponse(c, http.StatusOK, "Marked read", nil)
}