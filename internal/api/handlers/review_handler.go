package handlers

import (
    "net/http"
    "github.com/North-Pixels-Labs/quick-bite/internal/api/middleware"
    "github.com/North-Pixels-Labs/quick-bite/internal/domain/models"
    "github.com/North-Pixels-Labs/quick-bite/internal/domain/repositories"
    "github.com/North-Pixels-Labs/quick-bite/internal/utils"
    "github.com/gin-gonic/gin"
    "github.com/google/uuid"
)

type ReviewHandler struct { repo *repositories.ReviewRepository; restaurantRepo *repositories.RestaurantRepository; riderRepo *repositories.RiderRepository }

func NewReviewHandler(repo *repositories.ReviewRepository, restaurantRepo *repositories.RestaurantRepository, riderRepo *repositories.RiderRepository) *ReviewHandler { return &ReviewHandler{repo: repo, restaurantRepo: restaurantRepo, riderRepo: riderRepo} }

type createReviewReq struct { OrderID string `json:"order_id"`; RevieweeType string `json:"reviewee_type"`; RevieweeID string `json:"reviewee_id"`; Rating int `json:"rating"`; Comment *string `json:"comment"`; IsAnonymous bool `json:"is_anonymous"` }

func (h *ReviewHandler) Create(c *gin.Context) {
    uid, err := middleware.GetUserID(c)
    if err != nil { utils.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized"); return }
    var r createReviewReq
    if bindErr := c.ShouldBindJSON(&r); bindErr != nil { utils.ErrorResponse(c, http.StatusBadRequest, bindErr.Error()); return }
    oid, err := uuid.Parse(r.OrderID)
    if err != nil { utils.ErrorResponse(c, http.StatusBadRequest, "invalid order_id"); return }
    rid, err := uuid.Parse(r.RevieweeID)
    if err != nil { utils.ErrorResponse(c, http.StatusBadRequest, "invalid reviewee_id"); return }
    rv := &models.Review{OrderID: oid, ReviewerID: uid, RevieweeType: r.RevieweeType, RevieweeID: rid, Rating: r.Rating, Comment: r.Comment, IsAnonymous: r.IsAnonymous}
    if err := h.repo.Create(rv); err != nil { utils.ErrorResponse(c, http.StatusInternalServerError, err.Error()); return }
    if r.RevieweeType == "restaurant" {
        cnt, avg, e := h.repo.StatsForRestaurant(rid)
        if e == nil {
            rest, e2 := h.restaurantRepo.FindByID(rid)
            if e2 == nil { rest.TotalReviews = int(cnt); rest.Rating = avg; _ = h.restaurantRepo.Update(rest) }
        }
    } else if r.RevieweeType == "rider" {
        _, avg, e := h.repo.StatsForRider(rid)
        if e == nil {
            rd, e2 := h.riderRepo.FindByID(rid)
            if e2 == nil { rd.Rating = avg; _ = h.riderRepo.Update(rd) }
        }
    }
    utils.SuccessResponse(c, http.StatusCreated, "Created", rv)
}