package handlers

import (
    "net/http"
    "github.com/North-Pixels-Labs/quick-bite/internal/api/middleware"
    cs "github.com/North-Pixels-Labs/quick-bite/internal/services/cart"
    "github.com/North-Pixels-Labs/quick-bite/internal/utils"
    "github.com/gin-gonic/gin"
    "github.com/google/uuid"
)

type CartHandler struct { service *cs.CartService }

func NewCartHandler(service *cs.CartService) *CartHandler { return &CartHandler{service: service} }

func (h *CartHandler) Get(c *gin.Context) {
    uid, err := middleware.GetUserID(c)
    if err != nil { utils.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized"); return }
    cart, items, err := h.service.GetCart(c.Request.Context(), uid)
    if err != nil { utils.ErrorResponse(c, http.StatusInternalServerError, err.Error()); return }
    utils.SuccessResponse(c, http.StatusOK, "Cart", gin.H{"cart": cart, "items": items})
}

func (h *CartHandler) AddItem(c *gin.Context) {
    uid, err := middleware.GetUserID(c)
    if err != nil { utils.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized"); return }
    var req cs.AddItemRequest
    if bindErr := c.ShouldBindJSON(&req); bindErr != nil { utils.ErrorResponse(c, http.StatusBadRequest, bindErr.Error()); return }
    item, err := h.service.AddItem(c.Request.Context(), uid, &req)
    if err != nil { utils.ErrorResponse(c, http.StatusBadRequest, err.Error()); return }
    utils.SuccessResponse(c, http.StatusCreated, "Item added", item)
}

func (h *CartHandler) UpdateItem(c *gin.Context) {
    uid, err := middleware.GetUserID(c)
    if err != nil { utils.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized"); return }
    itemID, err := uuid.Parse(c.Param("itemId"))
    if err != nil { utils.ErrorResponse(c, http.StatusBadRequest, "Invalid itemId"); return }
    var req cs.UpdateItemRequest
    if bindErr := c.ShouldBindJSON(&req); bindErr != nil { utils.ErrorResponse(c, http.StatusBadRequest, bindErr.Error()); return }
    item, err := h.service.UpdateItem(c.Request.Context(), uid, itemID, &req)
    if err != nil { utils.ErrorResponse(c, http.StatusBadRequest, err.Error()); return }
    utils.SuccessResponse(c, http.StatusOK, "Item updated", item)
}

func (h *CartHandler) RemoveItem(c *gin.Context) {
    uid, err := middleware.GetUserID(c)
    if err != nil { utils.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized"); return }
    itemID, err := uuid.Parse(c.Param("itemId"))
    if err != nil { utils.ErrorResponse(c, http.StatusBadRequest, "Invalid itemId"); return }
    if err := h.service.RemoveItem(c.Request.Context(), uid, itemID); err != nil { utils.ErrorResponse(c, http.StatusInternalServerError, err.Error()); return }
    utils.SuccessResponse(c, http.StatusOK, "Item removed", nil)
}

func (h *CartHandler) Clear(c *gin.Context) {
    uid, err := middleware.GetUserID(c)
    if err != nil { utils.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized"); return }
    if err := h.service.Clear(c.Request.Context(), uid); err != nil { utils.ErrorResponse(c, http.StatusInternalServerError, err.Error()); return }
    utils.SuccessResponse(c, http.StatusOK, "Cart cleared", nil)
}