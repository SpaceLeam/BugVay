package middleware

import (
	"crypto/subtle"
	"net/http"

	"github.com/gin-gonic/gin"
)

// AuthMiddleware enforces API key authentication
func AuthMiddleware(authToken string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Fail securely if server-side auth token is not configured
		if authToken == "" {
			c.AbortWithStatusJSON(http.StatusInternalServerError, APIError{
				Code:    http.StatusInternalServerError,
				Message: "Server authentication configuration error",
			})
			return
		}

		apiKey := c.GetHeader("X-API-Key")

		// ConstantTimeCompare to prevent timing attacks
		if subtle.ConstantTimeCompare([]byte(apiKey), []byte(authToken)) != 1 {
			c.AbortWithStatusJSON(http.StatusUnauthorized, APIError{
				Code:    http.StatusUnauthorized,
				Message: "Unauthorized: Invalid or missing API key",
			})
			return
		}

		c.Next()
	}
}
