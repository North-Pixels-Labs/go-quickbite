package handlers

import (
    "net/http"
    "github.com/North-Pixels-Labs/quick-bite/internal/api/middleware"
    rsvc "github.com/North-Pixels-Labs/quick-bite/internal/services/rider"
    "github.com/North-Pixels-Labs/quick-bite/internal/utils"
    "github.com/gin-gonic/gin"
    "github.com/google/uuid"
    "time"
)

type RiderHandler struct { service *rsvc.RiderService }

func NewRiderHandler(service *rsvc.RiderService) *RiderHandler { return &RiderHandler{service: service} }

func (h *RiderHandler) Me(c *gin.Context) {
    uid, err := middleware.GetUserID(c)
    if err != nil { utils.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized"); return }
    r, err := h.service.GetMe(c.Request.Context(), uid)
    if err != nil { utils.ErrorResponse(c, http.StatusNotFound, "Not found"); return }
    utils.SuccessResponse(c, http.StatusOK, "Rider", r)
}

func (h *RiderHandler) SetOnline(c *gin.Context) {
    uid, err := middleware.GetUserID(c)
    if err != nil { utils.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized"); return }
    var req struct{ Online bool `json:"online"` }
    if bindErr := c.ShouldBindJSON(&req); bindErr != nil { utils.ErrorResponse(c, http.StatusBadRequest, bindErr.Error()); return }
    r, err := h.service.SetOnline(c.Request.Context(), uid, req.Online)
    if err != nil { utils.ErrorResponse(c, http.StatusBadRequest, err.Error()); return }
    utils.SuccessResponse(c, http.StatusOK, "Updated", r)
}

func (h *RiderHandler) SetAvailable(c *gin.Context) {
    uid, err := middleware.GetUserID(c)
    if err != nil { utils.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized"); return }
    var req struct{ Available bool `json:"available"` }
    if bindErr := c.ShouldBindJSON(&req); bindErr != nil { utils.ErrorResponse(c, http.StatusBadRequest, bindErr.Error()); return }
    r, err := h.service.SetAvailable(c.Request.Context(), uid, req.Available)
    if err != nil { utils.ErrorResponse(c, http.StatusBadRequest, err.Error()); return }
    utils.SuccessResponse(c, http.StatusOK, "Updated", r)
}

func (h *RiderHandler) UpdateLocation(c *gin.Context) {
    uid, err := middleware.GetUserID(c)
    if err != nil { utils.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized"); return }
    var req struct{ Latitude float64 `json:"latitude"`; Longitude float64 `json:"longitude"` }
    if bindErr := c.ShouldBindJSON(&req); bindErr != nil { utils.ErrorResponse(c, http.StatusBadRequest, bindErr.Error()); return }
    r, err := h.service.UpdateLocation(c.Request.Context(), uid, req.Latitude, req.Longitude)
    if err != nil { utils.ErrorResponse(c, http.StatusBadRequest, err.Error()); return }
    utils.SuccessResponse(c, http.StatusOK, "Updated", r)
}

func (h *RiderHandler) AddDocument(c *gin.Context) {
    uid, err := middleware.GetUserID(c)
    if err != nil { utils.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized"); return }

    // Parse multipart form
    documentType := c.PostForm("document_type")
    if documentType == "" {
        utils.ErrorResponse(c, http.StatusBadRequest, "document_type is required")
        return
    }

    file, err := c.FormFile("file")
    if err != nil {
        utils.ErrorResponse(c, http.StatusBadRequest, "file is required")
        return
    }

    // Validate document type
    validTypes := []string{"id_card", "drivers_license", "vehicle_registration", "vehicle_insurance", "background_check", "medical_certificate"}
    isValid := false
    for _, t := range validTypes {
        if documentType == t {
            isValid = true
            break
        }
    }
    if !isValid {
        utils.ErrorResponse(c, http.StatusBadRequest, "invalid document_type")
        return
    }

    // Save file (this will be implemented in the service)
    d, err := h.service.AddDocument(c.Request.Context(), uid, documentType, file)
    if err != nil {
        utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
        return
    }
    utils.SuccessResponse(c, http.StatusCreated, "Document added", d)
}

func (h *RiderHandler) ListDocuments(c *gin.Context) {
    uid, err := middleware.GetUserID(c)
    if err != nil { utils.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized"); return }
    list, err := h.service.ListDocuments(c.Request.Context(), uid)
    if err != nil { utils.ErrorResponse(c, http.StatusInternalServerError, err.Error()); return }
    utils.SuccessResponse(c, http.StatusOK, "Documents", list)
}

func (h *RiderHandler) ListRequests(c *gin.Context) {
    uid, err := middleware.GetUserID(c)
    if err != nil { utils.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized"); return }
    list, err := h.service.ListRequests(c.Request.Context(), uid)
    if err != nil { utils.ErrorResponse(c, http.StatusInternalServerError, err.Error()); return }
    utils.SuccessResponse(c, http.StatusOK, "Requests", list)
}

func (h *RiderHandler) MarkRequestViewed(c *gin.Context) {
    uid, err := middleware.GetUserID(c)
    if err != nil { utils.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized"); return }
    oid, err := uuid.Parse(c.Param("id"))
    if err != nil { utils.ErrorResponse(c, http.StatusBadRequest, "Invalid id"); return }
    if err := h.service.MarkRequestViewed(c.Request.Context(), uid, oid); err != nil { utils.ErrorResponse(c, http.StatusBadRequest, err.Error()); return }
    utils.SuccessResponse(c, http.StatusOK, "Viewed", nil)
}

func (h *RiderHandler) DeclineRequest(c *gin.Context) {
    uid, err := middleware.GetUserID(c)
    if err != nil { utils.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized"); return }
    oid, err := uuid.Parse(c.Param("id"))
    if err != nil { utils.ErrorResponse(c, http.StatusBadRequest, "Invalid id"); return }
    if err := h.service.DeclineRequest(c.Request.Context(), uid, oid); err != nil { utils.ErrorResponse(c, http.StatusBadRequest, err.Error()); return }
    utils.SuccessResponse(c, http.StatusOK, "Declined", nil)
}

func (h *RiderHandler) ScheduleShift(c *gin.Context) {
    uid, err := middleware.GetUserID(c)
    if err != nil { utils.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized"); return }
    var req struct{ Start int64 `json:"start"` }
    if bindErr := c.ShouldBindJSON(&req); bindErr != nil { utils.ErrorResponse(c, http.StatusBadRequest, bindErr.Error()); return }
    sh, err := h.service.ScheduleShift(c.Request.Context(), uid, time.Unix(req.Start, 0))
    if err != nil { utils.ErrorResponse(c, http.StatusBadRequest, err.Error()); return }
    utils.SuccessResponse(c, http.StatusCreated, "Scheduled", sh)
}

func (h *RiderHandler) StartShift(c *gin.Context) {
    uid, err := middleware.GetUserID(c)
    if err != nil { utils.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized"); return }
    sid, err := uuid.Parse(c.Param("id"))
    if err != nil { utils.ErrorResponse(c, http.StatusBadRequest, "invalid id"); return }
    sh, err := h.service.StartShift(c.Request.Context(), uid, sid)
    if err != nil { utils.ErrorResponse(c, http.StatusBadRequest, err.Error()); return }
    utils.SuccessResponse(c, http.StatusOK, "Started", sh)
}

func (h *RiderHandler) EndShift(c *gin.Context) {
    uid, err := middleware.GetUserID(c)
    if err != nil { utils.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized"); return }
    sid, err := uuid.Parse(c.Param("id"))
    if err != nil { utils.ErrorResponse(c, http.StatusBadRequest, "invalid id"); return }
    sh, err := h.service.EndShift(c.Request.Context(), uid, sid)
    if err != nil { utils.ErrorResponse(c, http.StatusBadRequest, err.Error()); return }
    utils.SuccessResponse(c, http.StatusOK, "Ended", sh)
}

func (h *RiderHandler) ListShifts(c *gin.Context) {
    uid, err := middleware.GetUserID(c)
    if err != nil { utils.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized"); return }
    list, err := h.service.ListShifts(c.Request.Context(), uid)
    if err != nil { utils.ErrorResponse(c, http.StatusInternalServerError, err.Error()); return }
    utils.SuccessResponse(c, http.StatusOK, "Shifts", list)
}

func (h *RiderHandler) ActiveDeliveries(c *gin.Context) {
    uid, err := middleware.GetUserID(c)
    if err != nil { utils.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized"); return }
    list, err := h.service.ActiveDeliveries(c.Request.Context(), uid)
    if err != nil { utils.ErrorResponse(c, http.StatusInternalServerError, err.Error()); return }
    utils.SuccessResponse(c, http.StatusOK, "Active deliveries", list)
}

func (h *RiderHandler) EarningsSummary(c *gin.Context) {
    uid, err := middleware.GetUserID(c)
    if err != nil { utils.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized"); return }
    period := c.Query("period")
    var start, end time.Time
    now := time.Now()
    switch period {
    case "today":
        start = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
        end = time.Date(now.Year(), now.Month(), now.Day(), 23, 59, 59, 0, now.Location())
    case "week":
        wd := int(now.Weekday())
        start = time.Date(now.Year(), now.Month(), now.Day()-wd, 0, 0, 0, 0, now.Location())
        end = start.AddDate(0, 0, 7).Add(-time.Second)
    default:
        s := c.Query("start")
        e := c.Query("end")
        if s == "" || e == "" { utils.ErrorResponse(c, http.StatusBadRequest, "missing range"); return }
        si, _ := uuid.Parse(c.Query("dummy")) ; _ = si
        ss, _ := time.Parse(time.RFC3339, s)
        ee, _ := time.Parse(time.RFC3339, e)
        start = ss; end = ee
    }
    total, count, err := h.service.EarningsSummaryBetween(c.Request.Context(), uid, start, end)
    if err != nil { utils.ErrorResponse(c, http.StatusInternalServerError, err.Error()); return }
    utils.SuccessResponse(c, http.StatusOK, "Summary", gin.H{"total_delivery_fee": total, "deliveries": count})
}
