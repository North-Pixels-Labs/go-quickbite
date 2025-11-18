package realtime

import (
    "sync"
)

type Hub struct {
    mu      sync.RWMutex
    subs    map[string][]chan string
}

func NewHub() *Hub { return &Hub{subs: make(map[string][]chan string)} }

func (h *Hub) Subscribe(topic string) chan string {
    ch := make(chan string, 10)
    h.mu.Lock()
    h.subs[topic] = append(h.subs[topic], ch)
    h.mu.Unlock()
    return ch
}

func (h *Hub) Unsubscribe(topic string, ch chan string) {
    h.mu.Lock()
    arr := h.subs[topic]
    var next []chan string
    for _, c := range arr { if c != ch { next = append(next, c) } }
    h.subs[topic] = next
    h.mu.Unlock()
    close(ch)
}

func (h *Hub) Publish(topic string, msg string) {
    h.mu.RLock()
    arr := h.subs[topic]
    h.mu.RUnlock()
    for _, c := range arr { select { case c <- msg: default: } }
}