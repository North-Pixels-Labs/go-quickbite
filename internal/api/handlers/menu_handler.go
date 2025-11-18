package handlers

import (
    "net/http"
    "github.com/North-Pixels-Labs/quick-bite/internal/api/middleware"
    rsvc "github.com/North-Pixels-Labs/quick-bite/internal/services/restaurant"
    "github.com/North-Pixels-Labs/quick-bite/internal/utils"
    "github.com/gin-gonic/gin"
    "github.com/google/uuid"
)

type MenuHandler struct {
    service *rsvc.RestaurantService
}

func NewMenuHandler(service *rsvc.RestaurantService) *MenuHandler {
    return &MenuHandler{service: service}
}

func (h *MenuHandler) CreateCategory(c *gin.Context) {
    userID, err := middleware.GetUserID(c)
    if err != nil { utils.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized"); return }
    idParam := c.Param("id")
    restID, err := uuid.Parse(idParam)
    if err != nil { utils.ErrorResponse(c, http.StatusBadRequest, "Invalid id"); return }
    var req rsvc.CreateCategoryRequest
    if err := c.ShouldBindJSON(&req); err != nil { utils.ErrorResponse(c, http.StatusBadRequest, err.Error()); return }
    cat, err := h.service.CreateCategory(c.Request.Context(), userID, restID, &req)
    if err != nil { utils.ErrorResponse(c, http.StatusForbidden, err.Error()); return }
    utils.SuccessResponse(c, http.StatusCreated, "Category created", cat)
}

func (h *MenuHandler) ListCategories(c *gin.Context) {
    idParam := c.Param("id")
    restID, err := uuid.Parse(idParam)
    if err != nil { utils.ErrorResponse(c, http.StatusBadRequest, "Invalid id"); return }
    list, err := h.service.ListCategories(c.Request.Context(), restID)
    if err != nil { utils.ErrorResponse(c, http.StatusInternalServerError, err.Error()); return }
    utils.SuccessResponse(c, http.StatusOK, "Categories", list)
}

func (h *MenuHandler) CreateItem(c *gin.Context) {
    userID, err := middleware.GetUserID(c)
    if err != nil { utils.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized"); return }
    idParam := c.Param("id")
    restID, err := uuid.Parse(idParam)
    if err != nil { utils.ErrorResponse(c, http.StatusBadRequest, "Invalid id"); return }
    var req rsvc.CreateItemRequest
    if err := c.ShouldBindJSON(&req); err != nil { utils.ErrorResponse(c, http.StatusBadRequest, err.Error()); return }
    item, err := h.service.CreateItem(c.Request.Context(), userID, restID, &req)
    if err != nil { utils.ErrorResponse(c, http.StatusForbidden, err.Error()); return }
    utils.SuccessResponse(c, http.StatusCreated, "Item created", item)
}

func (h *MenuHandler) ListItems(c *gin.Context) {
    idParam := c.Param("id")
    restID, err := uuid.Parse(idParam)
    if err != nil { utils.ErrorResponse(c, http.StatusBadRequest, "Invalid id"); return }
    list, err := h.service.ListItems(c.Request.Context(), restID)
    if err != nil { utils.ErrorResponse(c, http.StatusInternalServerError, err.Error()); return }
    utils.SuccessResponse(c, http.StatusOK, "Items", list)
}