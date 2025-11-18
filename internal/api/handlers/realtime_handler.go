package handlers

import (
    "fmt"
    "io"
    "github.com/gin-gonic/gin"
)

type RealtimeHandler struct { hub interface{ Subscribe(string) chan string; Unsubscribe(string, chan string) } }

func NewRealtimeHandler(h interface{ Subscribe(string) chan string; Unsubscribe(string, chan string) }) *RealtimeHandler { return &RealtimeHandler{hub: h} }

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