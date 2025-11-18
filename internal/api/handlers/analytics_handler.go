package handlers

import (
    "net/http"
    "time"
    "github.com/North-Pixels-Labs/quick-bite/internal/api/middleware"
    "github.com/North-Pixels-Labs/quick-bite/internal/domain/models"
    "github.com/North-Pixels-Labs/quick-bite/internal/services/analytics"
    "github.com/North-Pixels-Labs/quick-bite/internal/utils"
    "github.com/gin-gonic/gin"
    "github.com/google/uuid"
)

type AnalyticsHandler struct { s *analytics.AnalyticsService; restaurantRepo interface{ FindByID(uuid.UUID) (*models.Restaurant, error) } }

func NewAnalyticsHandler(s *analytics.AnalyticsService, restaurantRepo interface{ FindByID(uuid.UUID) (*models.Restaurant, error) }) *AnalyticsHandler { return &AnalyticsHandler{s: s, restaurantRepo: restaurantRepo} }

func (h *AnalyticsHandler) AdminAggregateDaily(c *gin.Context) {
    d := c.Query("date")
    if d == "" { utils.ErrorResponse(c, http.StatusBadRequest, "missing date"); return }
    dt, err := time.Parse("2006-01-02", d)
    if err != nil { utils.ErrorResponse(c, http.StatusBadRequest, "invalid date"); return }
    oa, err := h.s.AggregatePlatformDaily(dt)
    if err != nil { utils.ErrorResponse(c, http.StatusInternalServerError, err.Error()); return }
    utils.SuccessResponse(c, http.StatusOK, "Aggregated", oa)
}

func (h *AnalyticsHandler) AdminListPlatform(c *gin.Context) {
    start, end, ok := parseRange(c)
    if !ok { return }
    list, err := h.s.ListPlatformBetween(start, end)
    if err != nil { utils.ErrorResponse(c, http.StatusInternalServerError, err.Error()); return }
    utils.SuccessResponse(c, http.StatusOK, "Platform", list)
}

func (h *AnalyticsHandler) RestaurantAggregateDaily(c *gin.Context) {
    uid, err := middleware.GetUserID(c)
    if err != nil { utils.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized"); return }
    id, err := uuid.Parse(c.Param("id"))
    if err != nil { utils.ErrorResponse(c, http.StatusBadRequest, "invalid id"); return }
    rest, err := h.restaurantRepo.FindByID(id)
    if err != nil { utils.ErrorResponse(c, http.StatusNotFound, "Not found"); return }
    if rest.OwnerID != uid { utils.ErrorResponse(c, http.StatusForbidden, "forbidden"); return }
    d := c.Query("date")
    if d == "" { utils.ErrorResponse(c, http.StatusBadRequest, "missing date"); return }
    dt, err := time.Parse("2006-01-02", d)
    if err != nil { utils.ErrorResponse(c, http.StatusBadRequest, "invalid date"); return }
    oa, err := h.s.AggregateRestaurantDaily(dt, id)
    if err != nil { utils.ErrorResponse(c, http.StatusInternalServerError, err.Error()); return }
    utils.SuccessResponse(c, http.StatusOK, "Aggregated", oa)
}

func (h *AnalyticsHandler) RestaurantListDaily(c *gin.Context) {
    uid, err := middleware.GetUserID(c)
    if err != nil { utils.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized"); return }
    id, err := uuid.Parse(c.Param("id"))
    if err != nil { utils.ErrorResponse(c, http.StatusBadRequest, "invalid id"); return }
    rest, err := h.restaurantRepo.FindByID(id)
    if err != nil { utils.ErrorResponse(c, http.StatusNotFound, "Not found"); return }
    if rest.OwnerID != uid { utils.ErrorResponse(c, http.StatusForbidden, "forbidden"); return }
    start, end, ok := parseRange(c)
    if !ok { return }
    list, err := h.s.ListRestaurantBetween(id, start, end)
    if err != nil { utils.ErrorResponse(c, http.StatusInternalServerError, err.Error()); return }
    utils.SuccessResponse(c, http.StatusOK, "Analytics", list)
}

func (h *AnalyticsHandler) AdminAggregateWeekly(c *gin.Context) {
    start, end, ok := parseRange(c)
    if !ok { return }
    _, err := h.s.AggregatePlatformRange("weekly", start, end)
    if err != nil { utils.ErrorResponse(c, http.StatusInternalServerError, err.Error()); return }
    utils.SuccessResponse(c, http.StatusOK, "Aggregated", nil)
}

func (h *AnalyticsHandler) AdminListPlatformWeekly(c *gin.Context) {
    start, end, ok := parseRange(c)
    if !ok { return }
    list, err := h.s.ListPlatformSummary("weekly", start, end)
    if err != nil { utils.ErrorResponse(c, http.StatusInternalServerError, err.Error()); return }
    utils.SuccessResponse(c, http.StatusOK, "Platform weekly", list)
}

func (h *AnalyticsHandler) AdminAggregateMonthly(c *gin.Context) {
    ym := c.Query("month")
    if ym == "" { utils.ErrorResponse(c, http.StatusBadRequest, "missing month"); return }
    t, err := time.Parse("2006-01", ym)
    if err != nil { utils.ErrorResponse(c, http.StatusBadRequest, "invalid month"); return }
    start := time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, t.Location())
    end := start.AddDate(0, 1, 0).Add(-time.Nanosecond)
    _, err = h.s.AggregatePlatformRange("monthly", start, end)
    if err != nil { utils.ErrorResponse(c, http.StatusInternalServerError, err.Error()); return }
    utils.SuccessResponse(c, http.StatusOK, "Aggregated", nil)
}

func (h *AnalyticsHandler) AdminListPlatformMonthly(c *gin.Context) {
    ym := c.Query("month")
    if ym == "" { utils.ErrorResponse(c, http.StatusBadRequest, "missing month"); return }
    t, err := time.Parse("2006-01", ym)
    if err != nil { utils.ErrorResponse(c, http.StatusBadRequest, "invalid month"); return }
    start := time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, t.Location())
    end := start.AddDate(0, 1, 0).Add(-time.Nanosecond)
    list, err := h.s.ListPlatformSummary("monthly", start, end)
    if err != nil { utils.ErrorResponse(c, http.StatusInternalServerError, err.Error()); return }
    utils.SuccessResponse(c, http.StatusOK, "Platform monthly", list)
}

func (h *AnalyticsHandler) RestaurantAggregateWeekly(c *gin.Context) {
    uid, err := middleware.GetUserID(c)
    if err != nil { utils.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized"); return }
    id, err := uuid.Parse(c.Param("id"))
    if err != nil { utils.ErrorResponse(c, http.StatusBadRequest, "invalid id"); return }
    rest, err := h.restaurantRepo.FindByID(id)
    if err != nil { utils.ErrorResponse(c, http.StatusNotFound, "Not found"); return }
    if rest.OwnerID != uid { utils.ErrorResponse(c, http.StatusForbidden, "forbidden"); return }
    start, end, ok := parseRange(c)
    if !ok { return }
    _, err = h.s.AggregateRestaurantRange("weekly", start, end, id)
    if err != nil { utils.ErrorResponse(c, http.StatusInternalServerError, err.Error()); return }
    utils.SuccessResponse(c, http.StatusOK, "Aggregated", nil)
}

func (h *AnalyticsHandler) RestaurantListWeekly(c *gin.Context) {
    uid, err := middleware.GetUserID(c)
    if err != nil { utils.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized"); return }
    id, err := uuid.Parse(c.Param("id"))
    if err != nil { utils.ErrorResponse(c, http.StatusBadRequest, "invalid id"); return }
    rest, err := h.restaurantRepo.FindByID(id)
    if err != nil { utils.ErrorResponse(c, http.StatusNotFound, "Not found"); return }
    if rest.OwnerID != uid { utils.ErrorResponse(c, http.StatusForbidden, "forbidden"); return }
    start, end, ok := parseRange(c)
    if !ok { return }
    list, err := h.s.ListRestaurantSummary("weekly", id, start, end)
    if err != nil { utils.ErrorResponse(c, http.StatusInternalServerError, err.Error()); return }
    utils.SuccessResponse(c, http.StatusOK, "Weekly", list)
}

func (h *AnalyticsHandler) RestaurantAggregateMonthly(c *gin.Context) {
    uid, err := middleware.GetUserID(c)
    if err != nil { utils.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized"); return }
    id, err := uuid.Parse(c.Param("id"))
    if err != nil { utils.ErrorResponse(c, http.StatusBadRequest, "invalid id"); return }
    rest, err := h.restaurantRepo.FindByID(id)
    if err != nil { utils.ErrorResponse(c, http.StatusNotFound, "Not found"); return }
    if rest.OwnerID != uid { utils.ErrorResponse(c, http.StatusForbidden, "forbidden"); return }
    ym := c.Query("month")
    if ym == "" { utils.ErrorResponse(c, http.StatusBadRequest, "missing month"); return }
    t, err := time.Parse("2006-01", ym)
    if err != nil { utils.ErrorResponse(c, http.StatusBadRequest, "invalid month"); return }
    start := time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, t.Location())
    end := start.AddDate(0, 1, 0).Add(-time.Nanosecond)
    _, err = h.s.AggregateRestaurantRange("monthly", start, end, id)
    if err != nil { utils.ErrorResponse(c, http.StatusInternalServerError, err.Error()); return }
    utils.SuccessResponse(c, http.StatusOK, "Aggregated", nil)
}

func (h *AnalyticsHandler) RestaurantListMonthly(c *gin.Context) {
    uid, err := middleware.GetUserID(c)
    if err != nil { utils.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized"); return }
    id, err := uuid.Parse(c.Param("id"))
    if err != nil { utils.ErrorResponse(c, http.StatusBadRequest, "invalid id"); return }
    rest, err := h.restaurantRepo.FindByID(id)
    if err != nil { utils.ErrorResponse(c, http.StatusNotFound, "Not found"); return }
    if rest.OwnerID != uid { utils.ErrorResponse(c, http.StatusForbidden, "forbidden"); return }
    ym := c.Query("month")
    if ym == "" { utils.ErrorResponse(c, http.StatusBadRequest, "missing month"); return }
    t, err := time.Parse("2006-01", ym)
    if err != nil { utils.ErrorResponse(c, http.StatusBadRequest, "invalid month"); return }
    start := time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, t.Location())
    end := start.AddDate(0, 1, 0).Add(-time.Nanosecond)
    list, err := h.s.ListRestaurantSummary("monthly", id, start, end)
    if err != nil { utils.ErrorResponse(c, http.StatusInternalServerError, err.Error()); return }
    utils.SuccessResponse(c, http.StatusOK, "Monthly", list)
}

func parseRange(c *gin.Context) (time.Time, time.Time, bool) {
    s := c.Query("start")
    e := c.Query("end")
    if s == "" || e == "" { utils.ErrorResponse(c, http.StatusBadRequest, "missing start/end"); return time.Time{}, time.Time{}, false }
    ss, err := time.Parse("2006-01-02", s)
    if err != nil { utils.ErrorResponse(c, http.StatusBadRequest, "invalid start"); return time.Time{}, time.Time{}, false }
    ee, err := time.Parse("2006-01-02", e)
    if err != nil { utils.ErrorResponse(c, http.StatusBadRequest, "invalid end"); return time.Time{}, time.Time{}, false }
    return ss, ee, true
}