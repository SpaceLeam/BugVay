package middleware

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestErrorHandler_InternalServerError_LeaksDetails(t *testing.T) {
	// Setup Gin
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(ErrorHandler())

	// Define a route that triggers an internal error
	r.GET("/error", func(c *gin.Context) {
		// Simulate a database error or similar sensitive error
		c.Error(errors.New("database connection failed: connection refused"))
	})

	// Create a request
	req, _ := http.NewRequest(http.MethodGet, "/error", nil)
	w := httptest.NewRecorder()

	// Perform the request
	r.ServeHTTP(w, req)

	// Check status code
	if w.Code != http.StatusInternalServerError {
		t.Errorf("expected status code %d, got %d", http.StatusInternalServerError, w.Code)
	}

	// Check body for leaked details
	body := w.Body.String()
	if strings.Contains(body, "database connection failed") {
		t.Errorf("security vulnerability: internal error details leaked in response: %s", body)
	}
}
