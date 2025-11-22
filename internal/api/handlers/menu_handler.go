package handlers

import (
    "net/http"
    "github.com/North-Pixels-Labs/quick-bite/internal/api/middleware"
    rsvc "github.com/North-Pixels-Labs/quick-bite/internal/services/restaurant"
    "github.com/North-Pixels-Labs/quick-bite/internal/services/upload"
    "github.com/North-Pixels-Labs/quick-bite/internal/utils"
    "github.com/gin-gonic/gin"
    "github.com/google/uuid"
)

type MenuHandler struct {
    service *rsvc.RestaurantService
    upload  *upload.UploadService
}

func NewMenuHandler(service *rsvc.RestaurantService, upload *upload.UploadService) *MenuHandler {
    return &MenuHandler{service: service, upload: upload}
}

func (h *MenuHandler) CreateCategory(c *gin.Context) {
    userID, err := middleware.GetUserID(c)
    if err != nil { utils.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized"); return }
    idParam := c.Param("id")
    restID, err := uuid.Parse(idParam)
    if err != nil { utils.ErrorResponse(c, http.StatusBadRequest, "Invalid id"); return }
    var req rsvc.CreateCategoryRequest
    if bindErr := c.ShouldBindJSON(&req); bindErr != nil { utils.ErrorResponse(c, http.StatusBadRequest, bindErr.Error()); return }
    cat, err := h.service.CreateCategory(c.Request.Context(), userID, restID, &req)
    if err != nil { utils.ErrorResponse(c, http.StatusForbidden, err.Error()); return }
    utils.SuccessResponse(c, http.StatusCreated, "Category created", cat)
}

func (h *MenuHandler) UpdateCategory(c *gin.Context) {
    userID, err := middleware.GetUserID(c)
    if err != nil { utils.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized"); return }
    restID, err := uuid.Parse(c.Param("id"))
    if err != nil { utils.ErrorResponse(c, http.StatusBadRequest, "Invalid id"); return }
    categoryID, err := uuid.Parse(c.Param("categoryId"))
    if err != nil { utils.ErrorResponse(c, http.StatusBadRequest, "Invalid categoryId"); return }
    var req rsvc.UpdateCategoryRequest
    if bindErr := c.ShouldBindJSON(&req); bindErr != nil { utils.ErrorResponse(c, http.StatusBadRequest, bindErr.Error()); return }
    cat, err := h.service.UpdateCategory(c.Request.Context(), userID, restID, categoryID, &req)
    if err != nil { utils.ErrorResponse(c, http.StatusForbidden, err.Error()); return }
    utils.SuccessResponse(c, http.StatusOK, "Category updated", cat)
}

func (h *MenuHandler) DeleteCategory(c *gin.Context) {
    userID, err := middleware.GetUserID(c)
    if err != nil { utils.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized"); return }
    restID, err := uuid.Parse(c.Param("id"))
    if err != nil { utils.ErrorResponse(c, http.StatusBadRequest, "Invalid id"); return }
    categoryID, err := uuid.Parse(c.Param("categoryId"))
    if err != nil { utils.ErrorResponse(c, http.StatusBadRequest, "Invalid categoryId"); return }
    if err := h.service.DeleteCategory(c.Request.Context(), userID, restID, categoryID); err != nil { utils.ErrorResponse(c, http.StatusForbidden, err.Error()); return }
    utils.SuccessResponse(c, http.StatusOK, "Category deleted", nil)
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
    if bindErr := c.ShouldBindJSON(&req); bindErr != nil { utils.ErrorResponse(c, http.StatusBadRequest, bindErr.Error()); return }
    item, err := h.service.CreateItem(c.Request.Context(), userID, restID, &req)
    if err != nil { utils.ErrorResponse(c, http.StatusForbidden, err.Error()); return }
    utils.SuccessResponse(c, http.StatusCreated, "Item created", item)
}

func (h *MenuHandler) UpdateItem(c *gin.Context) {
    userID, err := middleware.GetUserID(c)
    if err != nil { utils.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized"); return }
    restID, err := uuid.Parse(c.Param("id"))
    if err != nil { utils.ErrorResponse(c, http.StatusBadRequest, "Invalid id"); return }
    itemID, err := uuid.Parse(c.Param("itemId"))
    if err != nil { utils.ErrorResponse(c, http.StatusBadRequest, "Invalid itemId"); return }
    var req rsvc.UpdateItemRequest
    if bindErr := c.ShouldBindJSON(&req); bindErr != nil { utils.ErrorResponse(c, http.StatusBadRequest, bindErr.Error()); return }
    item, err := h.service.UpdateItem(c.Request.Context(), userID, restID, itemID, &req)
    if err != nil { utils.ErrorResponse(c, http.StatusForbidden, err.Error()); return }
    utils.SuccessResponse(c, http.StatusOK, "Item updated", item)
}

func (h *MenuHandler) DeleteItem(c *gin.Context) {
    userID, err := middleware.GetUserID(c)
    if err != nil { utils.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized"); return }
    restID, err := uuid.Parse(c.Param("id"))
    if err != nil { utils.ErrorResponse(c, http.StatusBadRequest, "Invalid id"); return }
    itemID, err := uuid.Parse(c.Param("itemId"))
    if err != nil { utils.ErrorResponse(c, http.StatusBadRequest, "Invalid itemId"); return }
    if err := h.service.DeleteItem(c.Request.Context(), userID, restID, itemID); err != nil { utils.ErrorResponse(c, http.StatusForbidden, err.Error()); return }
    utils.SuccessResponse(c, http.StatusOK, "Item deleted", nil)
}

func (h *MenuHandler) ListItems(c *gin.Context) {
    idParam := c.Param("id")
    restID, err := uuid.Parse(idParam)
    if err != nil { utils.ErrorResponse(c, http.StatusBadRequest, "Invalid id"); return }
    list, err := h.service.ListItems(c.Request.Context(), restID)
    if err != nil { utils.ErrorResponse(c, http.StatusInternalServerError, err.Error()); return }
    utils.SuccessResponse(c, http.StatusOK, "Items", list)
}

func (h *MenuHandler) UploadItemImage(c *gin.Context) {
    userID, err := middleware.GetUserID(c)
    if err != nil { utils.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized"); return }
    restID, err := uuid.Parse(c.Param("id"))
    if err != nil { utils.ErrorResponse(c, http.StatusBadRequest, "Invalid id"); return }
    itemID, err := uuid.Parse(c.Param("itemId"))
    if err != nil { utils.ErrorResponse(c, http.StatusBadRequest, "Invalid itemId"); return }
    file, err := c.FormFile("image")
    if err != nil { utils.ErrorResponse(c, http.StatusBadRequest, "image file required"); return }
    url, err := h.upload.SaveImage(file)
    if err != nil { utils.ErrorResponse(c, http.StatusBadRequest, err.Error()); return }
    item, err := h.service.UpdateItemImage(c.Request.Context(), userID, restID, itemID, url)
    if err != nil { utils.ErrorResponse(c, http.StatusForbidden, err.Error()); return }
    utils.SuccessResponse(c, http.StatusOK, "Image uploaded", item)
}

func (h *MenuHandler) DeleteItemImage(c *gin.Context) {
    userID, err := middleware.GetUserID(c)
    if err != nil { utils.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized"); return }
    restID, err := uuid.Parse(c.Param("id"))
    if err != nil { utils.ErrorResponse(c, http.StatusBadRequest, "Invalid id"); return }
    itemID, err := uuid.Parse(c.Param("itemId"))
    if err != nil { utils.ErrorResponse(c, http.StatusBadRequest, "Invalid itemId"); return }
    item, err := h.service.DeleteItemImage(c.Request.Context(), userID, restID, itemID)
    if err != nil { utils.ErrorResponse(c, http.StatusForbidden, err.Error()); return }
    utils.SuccessResponse(c, http.StatusOK, "Image deleted", item)
}

func (h *MenuHandler) UpdateItemAvailability(c *gin.Context) {
    userID, err := middleware.GetUserID(c)
    if err != nil { utils.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized"); return }
    restID, err := uuid.Parse(c.Param("id"))
    if err != nil { utils.ErrorResponse(c, http.StatusBadRequest, "Invalid id"); return }
    itemID, err := uuid.Parse(c.Param("itemId"))
    if err != nil { utils.ErrorResponse(c, http.StatusBadRequest, "Invalid itemId"); return }
    var req rsvc.UpdateItemAvailabilityRequest
    if bindErr := c.ShouldBindJSON(&req); bindErr != nil { utils.ErrorResponse(c, http.StatusBadRequest, bindErr.Error()); return }
    item, err := h.service.UpdateItemAvailability(c.Request.Context(), userID, restID, itemID, &req)
    if err != nil { utils.ErrorResponse(c, http.StatusForbidden, err.Error()); return }
    utils.SuccessResponse(c, http.StatusOK, "Availability updated", item)
}

func (h *MenuHandler) UpdateItemPrice(c *gin.Context) {
    userID, err := middleware.GetUserID(c)
    if err != nil { utils.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized"); return }
    restID, err := uuid.Parse(c.Param("id"))
    if err != nil { utils.ErrorResponse(c, http.StatusBadRequest, "Invalid id"); return }
    itemID, err := uuid.Parse(c.Param("itemId"))
    if err != nil { utils.ErrorResponse(c, http.StatusBadRequest, "Invalid itemId"); return }
    var req rsvc.UpdateItemPriceRequest
    if bindErr := c.ShouldBindJSON(&req); bindErr != nil { utils.ErrorResponse(c, http.StatusBadRequest, bindErr.Error()); return }
    item, err := h.service.UpdateItemPrice(c.Request.Context(), userID, restID, itemID, &req)
    if err != nil { utils.ErrorResponse(c, http.StatusForbidden, err.Error()); return }
    utils.SuccessResponse(c, http.StatusOK, "Price updated", item)
}