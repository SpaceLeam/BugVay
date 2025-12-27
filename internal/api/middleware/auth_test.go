package middleware

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestAuthMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name           string
		serverAuthToken string
		requestAuthKey string
		expectedStatus int
	}{
		{
			name:           "Valid API Key",
			serverAuthToken: "secret-key",
			requestAuthKey: "secret-key",
			expectedStatus: http.StatusOK,
		},
		{
			name:           "Invalid API Key",
			serverAuthToken: "secret-key",
			requestAuthKey: "wrong-key",
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:           "Missing API Key Header",
			serverAuthToken: "secret-key",
			requestAuthKey: "",
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:           "Server Config Missing",
			serverAuthToken: "",
			requestAuthKey: "any-key",
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := gin.New()
			r.Use(AuthMiddleware(tt.serverAuthToken))
			r.GET("/test", func(c *gin.Context) {
				c.Status(http.StatusOK)
			})

			req, _ := http.NewRequest("GET", "/test", nil)
			if tt.requestAuthKey != "" {
				req.Header.Set("X-API-Key", tt.requestAuthKey)
			}
			// Note: if requestAuthKey is empty string and we don't set header, it's equivalent to missing header (empty value)

			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("expected status %d, got %d", tt.expectedStatus, w.Code)
			}

			// If error, check response format
			if tt.expectedStatus != http.StatusOK {
				var errResp APIError
				if err := json.Unmarshal(w.Body.Bytes(), &errResp); err != nil {
					t.Errorf("expected APIError JSON response, got error: %v, body: %s", err, w.Body.String())
				}
			}
		})
	}
}
