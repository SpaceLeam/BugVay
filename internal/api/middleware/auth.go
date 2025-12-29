package middleware

import (
	"crypto/subtle"
	"net/http"

	"github.com/gin-gonic/gin"
)

// AuthMiddleware checks for the X-API-Key header
func AuthMiddleware(token string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// If no token is configured, we can either fail open or closed.
		// Security best practice is to fail closed if auth is expected but not configured.
		// However, for this middleware, we assume token MUST be set.
		if token == "" {
			c.AbortWithStatusJSON(http.StatusInternalServerError, APIError{
				Code:    http.StatusInternalServerError,
				Message: "Server authentication configuration error",
			})
			return
		}

		apiKey := c.GetHeader("X-API-Key")

		// ConstantTimeCompare to prevent timing attacks
		if subtle.ConstantTimeCompare([]byte(apiKey), []byte(token)) != 1 {
			c.AbortWithStatusJSON(http.StatusUnauthorized, APIError{
				Code:    http.StatusUnauthorized,
				Message: "Unauthorized",
			})
			return
		}

		c.Next()
	}
}
