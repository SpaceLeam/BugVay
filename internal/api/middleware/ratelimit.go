package middleware

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/time/rate"
)

// rateLimiter struct holds the limiter and the last time it was seen
type rateLimiter struct {
	limiter  *rate.Limiter
	lastSeen time.Time
}

var (
	// mu protects the visitors map
	mu sync.Mutex
	// visitors maps IP addresses to their rate limiters
	visitors = make(map[string]*rateLimiter)
)

// init starts a background goroutine to clean up old rate limiters
// This prevents memory leaks from visitors that never return
func init() {
	go func() {
		for {
			time.Sleep(1 * time.Minute)

			mu.Lock()
			for ip, v := range visitors {
				// Delete old entries directly during iteration (safe in Go)
				if time.Since(v.lastSeen) > 3*time.Minute {
					delete(visitors, ip)
				}
			}
			mu.Unlock()
		}
	}()
}

// getVisitor retrieves the rate limiter for a specific IP address
// If one doesn't exist, it creates a new one
func getVisitor(ip string) *rate.Limiter {
	mu.Lock()
	defer mu.Unlock()

	v, exists := visitors[ip]
	if !exists {
		// Limit: 10 requests per second
		// Burst: 20 requests
		limiter := rate.NewLimiter(10, 20)
		visitors[ip] = &rateLimiter{limiter, time.Now()}
		return limiter
	}

	v.lastSeen = time.Now()
	return v.limiter
}

// RateLimit is a middleware that limits requests based on IP address
func RateLimit() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Note: In production behind a proxy, ensure c.ClientIP() returns the correct IP.
		// You may need to configure r.SetTrustedProxies() in the router setup.
		limiter := getVisitor(c.ClientIP())
		if !limiter.Allow() {
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"code":    http.StatusTooManyRequests,
				"message": "Too many requests",
			})
			return
		}
		c.Next()
	}
}
