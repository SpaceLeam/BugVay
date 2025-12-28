package api

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/kokuroshesh/bugvay/internal/api/middleware"
)

func TestAuthMiddleware(t *testing.T) {
	// Set gin to test mode
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name           string
		serverToken    string
		requestHeader  string
		expectedStatus int
	}{
		{
			name:           "Valid Token",
			serverToken:    "secret-token",
			requestHeader:  "secret-token",
			expectedStatus: http.StatusOK,
		},
		{
			name:           "Invalid Token",
			serverToken:    "secret-token",
			requestHeader:  "wrong-token",
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:           "Missing Header",
			serverToken:    "secret-token",
			requestHeader:  "",
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:           "Server Token Not Configured",
			serverToken:    "",
			requestHeader:  "any-token",
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Setup router with middleware
			r := gin.New()
			r.Use(middleware.AuthMiddleware(tt.serverToken))
			r.GET("/test", func(c *gin.Context) {
				c.Status(http.StatusOK)
			})

			// Create request
			req, _ := http.NewRequest("GET", "/test", nil)
			if tt.requestHeader != "" {
				req.Header.Set("X-API-Key", tt.requestHeader)
			}

			// Record response
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("expected status %d, got %d", tt.expectedStatus, w.Code)
			}
		})
	}
}
