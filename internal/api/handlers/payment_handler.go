package handlers

import (
    "io"
    "net/http"
    "github.com/North-Pixels-Labs/quick-bite/internal/api/middleware"
    psvc "github.com/North-Pixels-Labs/quick-bite/internal/services/payment"
    "github.com/North-Pixels-Labs/quick-bite/internal/utils"
    "github.com/gin-gonic/gin"
    "github.com/google/uuid"
)

type PaymentHandler struct { service *psvc.PaymentService }

func NewPaymentHandler(service *psvc.PaymentService) *PaymentHandler { return &PaymentHandler{service: service} }

func (h *PaymentHandler) InitiatePayment(c *gin.Context) {
    userID, err := middleware.GetUserID(c)
    if err != nil { utils.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized"); return }
    orderID, err := uuid.Parse(c.Param("id"))
    if err != nil { utils.ErrorResponse(c, http.StatusBadRequest, "Invalid id"); return }
    var req psvc.InitiatePaymentRequest
    if bindErr := c.ShouldBindJSON(&req); bindErr != nil { utils.ErrorResponse(c, http.StatusBadRequest, bindErr.Error()); return }
    resp, err := h.service.InitiatePayment(c.Request.Context(), orderID, userID, &req)
    if err != nil { utils.ErrorResponse(c, http.StatusBadRequest, err.Error()); return }
    utils.SuccessResponse(c, http.StatusOK, "Payment initiated", resp)
}

func (h *PaymentHandler) PaystackWebhook(c *gin.Context) {
    sig := c.GetHeader("X-Paystack-Signature")
    body, err := io.ReadAll(c.Request.Body)
    if err != nil { utils.ErrorResponse(c, http.StatusBadRequest, "invalid body"); return }
    if err := h.service.HandlePaystackWebhook(c.Request.Context(), body, sig); err != nil {
        utils.ErrorResponse(c, http.StatusBadRequest, err.Error()); return
    }
    utils.SuccessResponse(c, http.StatusOK, "Webhook processed", nil)
}