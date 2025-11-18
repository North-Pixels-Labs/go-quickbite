package handlers

import (
    "net/http"
    "time"
    "github.com/North-Pixels-Labs/quick-bite/internal/services/finance"
    "github.com/North-Pixels-Labs/quick-bite/internal/utils"
    "github.com/gin-gonic/gin"
    "github.com/google/uuid"
)

type FinanceHandler struct { s *finance.FinanceService }

func NewFinanceHandler(s *finance.FinanceService) *FinanceHandler { return &FinanceHandler{s: s} }

func (h *FinanceHandler) ListPendingRestaurantPayouts(c *gin.Context) {
    list, err := h.s.ListPendingRestaurantPayouts()
    if err != nil { utils.ErrorResponse(c, http.StatusInternalServerError, err.Error()); return }
    utils.SuccessResponse(c, http.StatusOK, "Pending", list)
}

func (h *FinanceHandler) ListPendingRiderPayouts(c *gin.Context) {
    list, err := h.s.ListPendingRiderPayouts()
    if err != nil { utils.ErrorResponse(c, http.StatusInternalServerError, err.Error()); return }
    utils.SuccessResponse(c, http.StatusOK, "Pending", list)
}

type scheduleReq struct { ID string `json:"id"`; Amount int64 `json:"amount"`; PeriodStart int64 `json:"period_start"`; PeriodEnd int64 `json:"period_end"` }

func (h *FinanceHandler) ScheduleRestaurantPayout(c *gin.Context) {
    var r scheduleReq
    if err := c.ShouldBindJSON(&r); err != nil { utils.ErrorResponse(c, http.StatusBadRequest, err.Error()); return }
    rid, err := uuid.Parse(r.ID)
    if err != nil { utils.ErrorResponse(c, http.StatusBadRequest, "invalid id"); return }
    p, err := h.s.ScheduleRestaurantPayout(rid, r.Amount, time.Unix(r.PeriodStart, 0), time.Unix(r.PeriodEnd, 0))
    if err != nil { utils.ErrorResponse(c, http.StatusInternalServerError, err.Error()); return }
    utils.SuccessResponse(c, http.StatusCreated, "Scheduled", p)
}

func (h *FinanceHandler) ScheduleRiderPayout(c *gin.Context) {
    var r scheduleReq
    if err := c.ShouldBindJSON(&r); err != nil { utils.ErrorResponse(c, http.StatusBadRequest, err.Error()); return }
    rid, err := uuid.Parse(r.ID)
    if err != nil { utils.ErrorResponse(c, http.StatusBadRequest, "invalid id"); return }
    p, err := h.s.ScheduleRiderPayout(rid, r.Amount, time.Unix(r.PeriodStart, 0), time.Unix(r.PeriodEnd, 0))
    if err != nil { utils.ErrorResponse(c, http.StatusInternalServerError, err.Error()); return }
    utils.SuccessResponse(c, http.StatusCreated, "Scheduled", p)
}