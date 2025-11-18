package handlers

import (
    "fmt"
    "io"
    "github.com/North-Pixels-Labs/quick-bite/internal/services/realtime"
    "github.com/gin-gonic/gin"
)

type RealtimeHandler struct { hub *realtime.Hub }

func NewRealtimeHandler(hub *realtime.Hub) *RealtimeHandler { return &RealtimeHandler{hub: hub} }

func (h *RealtimeHandler) StreamOrder(c *gin.Context) {
    c.Header("Content-Type", "text/event-stream")
    c.Header("Cache-Control", "no-cache")
    c.Header("Connection", "keep-alive")
    topic := fmt.Sprintf("order:%s", c.Param("id"))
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