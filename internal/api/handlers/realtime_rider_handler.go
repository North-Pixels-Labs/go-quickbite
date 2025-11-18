package handlers

import (
    "fmt"
    "io"
    "github.com/North-Pixels-Labs/quick-bite/internal/api/middleware"
    "github.com/North-Pixels-Labs/quick-bite/internal/services/realtime"
    "github.com/gin-gonic/gin"
)

type RealtimeRiderHandler struct { hub *realtime.Hub }

func NewRealtimeRiderHandler(hub *realtime.Hub) *RealtimeRiderHandler { return &RealtimeRiderHandler{hub: hub} }

func (h *RealtimeRiderHandler) StreamMe(c *gin.Context) {
    uid, err := middleware.GetUserID(c)
    if err != nil { c.Status(401); return }
    topic := fmt.Sprintf("rider:%s", uid.String())
    c.Header("Content-Type", "text/event-stream")
    c.Header("Cache-Control", "no-cache")
    c.Header("Connection", "keep-alive")
    ch := h.hub.Subscribe(topic)
    defer h.hub.Unsubscribe(topic, ch)
    c.Stream(func(w io.Writer) bool {
        select {
        case msg := <-ch:
            c.SSEvent("message", msg)
            return true
        case <-c.Request.Context().Done():
            return false
        }
    })
}