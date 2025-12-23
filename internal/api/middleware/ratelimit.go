package middleware

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/time/rate"
)

type IPRateLimiter struct {
	ips    map[string]*rate.Limiter
	mu     sync.Mutex
	limit  rate.Limit
	burst  int
	seen   map[string]time.Time
}

func NewIPRateLimiter(r rate.Limit, b int) *IPRateLimiter {
	i := &IPRateLimiter{
		ips:  make(map[string]*rate.Limiter),
		seen: make(map[string]time.Time),
		limit: r, burst: b,
	}
	go func() {
		for range time.Tick(3 * time.Minute) {
			i.mu.Lock()
			for ip, t := range i.seen {
				if time.Since(t) > 3*time.Minute {
					delete(i.ips, ip); delete(i.seen, ip)
				}
			}
			i.mu.Unlock()
		}
	}()
	return i
}

func (i *IPRateLimiter) GetLimiter(ip string) *rate.Limiter {
	i.mu.Lock()
	defer i.mu.Unlock()
	i.seen[ip] = time.Now()
	if _, exists := i.ips[ip]; !exists {
		i.ips[ip] = rate.NewLimiter(i.limit, i.burst)
	}
	return i.ips[ip]
}

func RateLimit(rps int, burst int) gin.HandlerFunc {
	l := NewIPRateLimiter(rate.Limit(rps), burst)
	return func(c *gin.Context) {
		if !l.GetLimiter(c.ClientIP()).Allow() {
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"code": http.StatusTooManyRequests, "message": "Rate limit exceeded",
			})
			return
		}
		c.Next()
	}
}
