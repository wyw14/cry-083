package middleware

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

type bucket struct {
	minute int64
	count  int
}
type Limiter struct {
	mu      sync.Mutex
	limit   int
	clients map[string]bucket
	now     func() time.Time
}

func NewLimiter(limit int) *Limiter {
	return &Limiter{limit: limit, clients: make(map[string]bucket), now: time.Now}
}
func (l *Limiter) Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		client := c.ClientIP()
		minute := l.now().UTC().Unix() / 60
		l.mu.Lock()
		current := l.clients[client]
		if current.minute != minute {
			current = bucket{minute: minute}
		}
		current.count++
		l.clients[client] = current
		allowed := current.count <= l.limit
		l.mu.Unlock()
		if !allowed {
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{"error": gin.H{"code": "RATE_LIMITED", "message": "request rate exceeded", "fields": gin.H{}, "request_id": CurrentRequestID(c)}})
			return
		}
		c.Next()
	}
}
