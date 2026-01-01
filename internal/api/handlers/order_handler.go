package handlers

import (
    "net/http"
    "github.com/North-Pixels-Labs/quick-bite/internal/api/middleware"
    osvc "github.com/North-Pixels-Labs/quick-bite/internal/services/order"
    "github.com/North-Pixels-Labs/quick-bite/internal/utils"
    "github.com/gin-gonic/gin"
    "github.com/google/uuid"
)

type OrderHandler struct {
    service *osvc.OrderService
}

func NewOrderHandler(service *osvc.OrderService) *OrderHandler {
    return &OrderHandler{service: service}
}

func (h *OrderHandler) CreateOrder(c *gin.Context) {
    userID, err := middleware.GetUserID(c)
    if err != nil { utils.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized"); return }
    var req osvc.CreateOrderRequest
    if bindErr := c.ShouldBindJSON(&req); bindErr != nil { utils.ErrorResponse(c, http.StatusBadRequest, bindErr.Error()); return }
    resp, err := h.service.CreateOrder(c.Request.Context(), userID, &req)
    if err != nil { utils.ErrorResponse(c, http.StatusBadRequest, err.Error()); return }
    utils.SuccessResponse(c, http.StatusCreated, "Order created", resp)
}

func (h *OrderHandler) UpdateStatus(c *gin.Context) {
    userID, err := middleware.GetUserID(c)
    if err != nil { utils.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized"); return }
    id, err := uuid.Parse(c.Param("id"))
    if err != nil { utils.ErrorResponse(c, http.StatusBadRequest, "Invalid id"); return }
    var req struct{ Status string `json:"status" binding:"required"` }
    if bindErr := c.ShouldBindJSON(&req); bindErr != nil { utils.ErrorResponse(c, http.StatusBadRequest, bindErr.Error()); return }
    order, err := h.service.UpdateStatus(c.Request.Context(), userID, id, req.Status)
    if err != nil { utils.ErrorResponse(c, http.StatusBadRequest, err.Error()); return }
    utils.SuccessResponse(c, http.StatusOK, "Order updated", order)
}

func (h *OrderHandler) ConfirmDeliveryWithCode(c *gin.Context) {
    userID, err := middleware.GetUserID(c)
    if err != nil { utils.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized"); return }
    id, err := uuid.Parse(c.Param("id"))
    if err != nil { utils.ErrorResponse(c, http.StatusBadRequest, "Invalid id"); return }
    var req struct{ Code string `json:"code" binding:"required,len=4"` }
    if bindErr := c.ShouldBindJSON(&req); bindErr != nil { utils.ErrorResponse(c, http.StatusBadRequest, bindErr.Error()); return }
    order, err := h.service.ConfirmDeliveryWithCode(c.Request.Context(), userID, id, req.Code)
    if err != nil { utils.ErrorResponse(c, http.StatusBadRequest, err.Error()); return }
    utils.SuccessResponse(c, http.StatusOK, "Delivery confirmed", order)
}

func (h *OrderHandler) ConfirmDeliveryWithQR(c *gin.Context) {
    userID, err := middleware.GetUserID(c)
    if err != nil { utils.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized"); return }
    id, err := uuid.Parse(c.Param("id"))
    if err != nil { utils.ErrorResponse(c, http.StatusBadRequest, "Invalid id"); return }
    var req struct{ QR string `json:"qr" binding:"required"` }
    if bindErr := c.ShouldBindJSON(&req); bindErr != nil { utils.ErrorResponse(c, http.StatusBadRequest, bindErr.Error()); return }
    order, err := h.service.ConfirmDeliveryWithQR(c.Request.Context(), userID, id, req.QR)
    if err != nil { utils.ErrorResponse(c, http.StatusBadRequest, err.Error()); return }
    utils.SuccessResponse(c, http.StatusOK, "Delivery confirmed", order)
}

func (h *OrderHandler) CreateAssignments(c *gin.Context) {
    userID, err := middleware.GetUserID(c)
    if err != nil { utils.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized"); return }
    id, err := uuid.Parse(c.Param("id"))
    if err != nil { utils.ErrorResponse(c, http.StatusBadRequest, "Invalid id"); return }
    if err := h.service.CreateAssignmentRequests(c.Request.Context(), userID, id); err != nil { utils.ErrorResponse(c, http.StatusBadRequest, err.Error()); return }
    utils.SuccessResponse(c, http.StatusOK, "Assignments created", nil)
}

func (h *OrderHandler) AcceptAssignment(c *gin.Context) {
    userID, err := middleware.GetUserID(c)
    if err != nil { utils.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized"); return }
    id, err := uuid.Parse(c.Param("id"))
    if err != nil { utils.ErrorResponse(c, http.StatusBadRequest, "Invalid id"); return }
    order, err := h.service.AcceptAssignment(c.Request.Context(), userID, id)
    if err != nil { utils.ErrorResponse(c, http.StatusBadRequest, err.Error()); return }
    utils.SuccessResponse(c, http.StatusOK, "Assignment accepted", order)
}

func (h *OrderHandler) ListStatusHistory(c *gin.Context) {
    userID, err := middleware.GetUserID(c)
    if err != nil { utils.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized"); return }
    id, err := uuid.Parse(c.Param("id"))
    if err != nil { utils.ErrorResponse(c, http.StatusBadRequest, "Invalid id"); return }
    hs, err := h.service.ListStatusHistory(c.Request.Context(), userID, id)
    if err != nil { utils.ErrorResponse(c, http.StatusBadRequest, err.Error()); return }
    utils.SuccessResponse(c, http.StatusOK, "Status history", hs)
}

func (h *OrderHandler) GetOrderDetail(c *gin.Context) {
    userID, err := middleware.GetUserID(c)
    if err != nil { utils.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized"); return }
    id, err := uuid.Parse(c.Param("id"))
    if err != nil { utils.ErrorResponse(c, http.StatusBadRequest, "Invalid id"); return }
    d, err := h.service.GetOrderDetail(c.Request.Context(), userID, id)
    if err != nil { utils.ErrorResponse(c, http.StatusBadRequest, err.Error()); return }
    utils.SuccessResponse(c, http.StatusOK, "Order detail", d)
}

func (h *OrderHandler) ListRestaurantOrders(c *gin.Context) {
    userID, err := middleware.GetUserID(c)
    if err != nil { utils.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized"); return }
    restID, err := uuid.Parse(c.Param("id"))
    if err != nil { utils.ErrorResponse(c, http.StatusBadRequest, "Invalid id"); return }
    status := c.Query("status")
    list, err := h.service.ListOrdersForRestaurant(c.Request.Context(), userID, restID, status)
    if err != nil { utils.ErrorResponse(c, http.StatusBadRequest, err.Error()); return }
    utils.SuccessResponse(c, http.StatusOK, "Orders", list)
}

func (h *OrderHandler) ListCustomerOrders(c *gin.Context) {
    userID, err := middleware.GetUserID(c)
    if err != nil { utils.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized"); return }
    status := c.Query("status")
    list, err := h.service.ListOrdersForCustomer(c.Request.Context(), userID, status)
    if err != nil { utils.ErrorResponse(c, http.StatusBadRequest, err.Error()); return }
    utils.SuccessResponse(c, http.StatusOK, "Orders", list)
}
