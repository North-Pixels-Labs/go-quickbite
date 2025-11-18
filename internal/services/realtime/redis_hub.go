package realtime

import (
    "context"
    "sync"
    "github.com/North-Pixels-Labs/quick-bite/internal/config"
    "github.com/redis/go-redis/v9"
)

type RedisHub struct {
    mu   sync.Mutex
    rdb  *redis.Client
    subs map[string][]chan string
}

func NewRedisHub(cfg *config.Config) *RedisHub {
    rdb := redis.NewClient(&redis.Options{Addr: cfg.Redis.Host + ":" + cfg.Redis.Port, Password: cfg.Redis.Password})
    return &RedisHub{rdb: rdb, subs: make(map[string][]chan string)}
}

func (h *RedisHub) Subscribe(topic string) chan string {
    ch := make(chan string, 16)
    h.mu.Lock()
    h.subs[topic] = append(h.subs[topic], ch)
    h.mu.Unlock()
    go func() {
        ctx := context.Background()
        sub := h.rdb.Subscribe(ctx, topic)
        for msg := range sub.Channel() {
            select { case ch <- msg.Payload: default: }
        }
    }()
    return ch
}

func (h *RedisHub) Unsubscribe(topic string, ch chan string) {
    h.mu.Lock()
    arr := h.subs[topic]
    var next []chan string
    for _, c := range arr { if c != ch { next = append(next, c) } }
    h.subs[topic] = next
    h.mu.Unlock()
    close(ch)
}

func (h *RedisHub) Publish(topic string, msg string) {
    _ = h.rdb.Publish(context.Background(), topic, msg)
}