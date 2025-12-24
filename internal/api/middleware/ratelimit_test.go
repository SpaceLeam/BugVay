package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestRateLimitMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(RateLimitMiddleware())
	r.GET("/", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	// Helper to make requests
	makeRequest := func() int {
		w := httptest.NewRecorder()
		req, _ := http.NewRequest("GET", "/", nil)
		// Mock IP
		req.Header.Set("X-Forwarded-For", "1.2.3.4")
		r.ServeHTTP(w, req)
		return w.Code
	}

	// The limiter is configured with 10 rps and burst 20.
	// We should be able to make 20 requests immediately.
	for i := 0; i < 20; i++ {
		code := makeRequest()
		if code != http.StatusOK {
			t.Errorf("Request %d failed with code %d", i, code)
		}
	}

	// The 21st request should fail or succeed depending on how fast the loop ran,
    // but if we send many requests quickly we should eventually hit the limit.
    // Let's send 50 more requests and expect at least one 429.

    hitLimit := false
    for i := 0; i < 50; i++ {
        code := makeRequest()
        if code == http.StatusTooManyRequests {
            hitLimit = true
            break
        }
    }

    if !hitLimit {
        t.Error("Rate limit was not hit when sending excess requests")
    }
}
