package handlers

import (
    "fmt"
    "net/http"
    "github.com/North-Pixels-Labs/quick-bite/internal/api/middleware"
    "github.com/gin-gonic/gin"
    "github.com/gorilla/websocket"
)

type WSHandler struct { hub interface{ Subscribe(string) chan string; Unsubscribe(string, chan string) } }

func NewWSHandler(h interface{ Subscribe(string) chan string; Unsubscribe(string, chan string) }) *WSHandler { return &WSHandler{hub: h} }

var upgrader = websocket.Upgrader{ CheckOrigin: func(r *http.Request) bool { return true } }

func (h *WSHandler) OrdersStream(c *gin.Context) {
    conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
    if err != nil { return }
    topic := fmt.Sprintf("order:%s", c.Param("id"))
    ch := h.hub.Subscribe(topic)
    defer h.hub.Unsubscribe(topic, ch)
    for {
        select {
        case msg := <-ch:
            if err := conn.WriteMessage(websocket.TextMessage, []byte(msg)); err != nil { conn.Close(); return }
        case <-c.Request.Context().Done():
            conn.Close(); return
        }
    }
}

func (h *WSHandler) RiderMeStream(c *gin.Context) {
    _, err := middleware.GetUserID(c)
    if err != nil { c.Status(401); return }
    conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
    if err != nil { return }
    uid, _ := middleware.GetUserID(c)
    topic := fmt.Sprintf("rider:%s", uid.String())
    ch := h.hub.Subscribe(topic)
    defer h.hub.Unsubscribe(topic, ch)
    for {
        select {
        case msg := <-ch:
            if err := conn.WriteMessage(websocket.TextMessage, []byte(msg)); err != nil { conn.Close(); return }
        case <-c.Request.Context().Done():
            conn.Close(); return
        }
    }
}