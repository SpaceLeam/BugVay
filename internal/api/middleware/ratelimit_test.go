package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func TestRateLimit(t *testing.T) {
	// Setup
	gin.SetMode(gin.TestMode)
	r := gin.New()

	// Allow 2 requests per second with burst of 2
	r.Use(RateLimit(2, 2))

	r.GET("/test", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	// Helper to make a request
	makeRequest := func() int {
		w := httptest.NewRecorder()
		req, _ := http.NewRequest("GET", "/test", nil)
		r.ServeHTTP(w, req)
		return w.Code
	}

	// Test: First 2 requests should succeed (burst)
	if code := makeRequest(); code != http.StatusOK {
		t.Errorf("Expected 200 OK, got %d", code)
	}
	if code := makeRequest(); code != http.StatusOK {
		t.Errorf("Expected 200 OK, got %d", code)
	}

	// Test: 3rd request should fail immediately
	if code := makeRequest(); code != http.StatusTooManyRequests {
		t.Errorf("Expected 429 Too Many Requests, got %d", code)
	}

	// Test: Wait for refill (0.5s per token, need 1 token)
	// We wait slightly longer to be safe
	time.Sleep(600 * time.Millisecond)

	// Test: Should succeed again
	if code := makeRequest(); code != http.StatusOK {
		t.Errorf("Expected 200 OK after wait, got %d", code)
	}
}
