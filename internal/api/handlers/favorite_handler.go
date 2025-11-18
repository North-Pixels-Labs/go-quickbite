package handlers

import (
    "net/http"
    "github.com/North-Pixels-Labs/quick-bite/internal/api/middleware"
    "github.com/North-Pixels-Labs/quick-bite/internal/domain/repositories"
    "github.com/North-Pixels-Labs/quick-bite/internal/utils"
    "github.com/gin-gonic/gin"
    "github.com/google/uuid"
)

type FavoriteHandler struct { repo *repositories.FavoriteRepository }

func NewFavoriteHandler(repo *repositories.FavoriteRepository) *FavoriteHandler { return &FavoriteHandler{repo: repo} }

func (h *FavoriteHandler) ListRestaurants(c *gin.Context) {
    uid, err := middleware.GetUserID(c)
    if err != nil { utils.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized"); return }
    list, err := h.repo.ListRestaurants(uid)
    if err != nil { utils.ErrorResponse(c, http.StatusInternalServerError, err.Error()); return }
    utils.SuccessResponse(c, http.StatusOK, "Favorites", list)
}

type favReq struct { RestaurantID string `json:"restaurant_id"` }

func (h *FavoriteHandler) AddRestaurant(c *gin.Context) {
    uid, err := middleware.GetUserID(c)
    if err != nil { utils.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized"); return }
    var r favReq
    if bindErr := c.ShouldBindJSON(&r); bindErr != nil { utils.ErrorResponse(c, http.StatusBadRequest, bindErr.Error()); return }
    rid, parseErr := uuid.Parse(r.RestaurantID)
    if parseErr != nil { utils.ErrorResponse(c, http.StatusBadRequest, "invalid restaurant_id"); return }
    if err := h.repo.AddRestaurant(uid, rid); err != nil { utils.ErrorResponse(c, http.StatusInternalServerError, err.Error()); return }
    utils.SuccessResponse(c, http.StatusCreated, "Added", nil)
}

func (h *FavoriteHandler) RemoveRestaurant(c *gin.Context) {
    uid, err := middleware.GetUserID(c)
    if err != nil { utils.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized"); return }
    rid, err := uuid.Parse(c.Param("id"))
    if err != nil { utils.ErrorResponse(c, http.StatusBadRequest, "invalid id"); return }
    if err := h.repo.RemoveRestaurant(uid, rid); err != nil { utils.ErrorResponse(c, http.StatusInternalServerError, err.Error()); return }
    utils.SuccessResponse(c, http.StatusOK, "Removed", nil)
}