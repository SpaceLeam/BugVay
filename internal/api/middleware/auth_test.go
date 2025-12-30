package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestAuthMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name           string
		token          string
		headerKey      string
		headerValue    string
		expectedStatus int
	}{
		{
			name:           "Valid Token",
			token:          "secret-token",
			headerKey:      "X-API-Key",
			headerValue:    "secret-token",
			expectedStatus: http.StatusOK,
		},
		{
			name:           "Invalid Token",
			token:          "secret-token",
			headerKey:      "X-API-Key",
			headerValue:    "wrong-token",
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:           "Missing Header",
			token:          "secret-token",
			headerKey:      "X-API-Key",
			headerValue:    "",
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:           "Unconfigured Token (Empty String)",
			token:          "",
			headerKey:      "X-API-Key",
			headerValue:    "any-token",
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := gin.New()
			r.Use(AuthMiddleware(tt.token))
			r.GET("/test", func(c *gin.Context) {
				c.Status(http.StatusOK)
			})

			req, _ := http.NewRequest(http.MethodGet, "/test", nil)
			if tt.headerKey != "" {
				req.Header.Set(tt.headerKey, tt.headerValue)
			}
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
		})
	}
}
