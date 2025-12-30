package middleware

import (
	"crypto/subtle"
	"net/http"

	"github.com/gin-gonic/gin"
)

// AuthMiddleware enforces API key authentication
func AuthMiddleware(token string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Fail securely if no token is configured
		if token == "" {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
				"code":    http.StatusInternalServerError,
				"message": "Server authentication not configured",
			})
			return
		}

		apiKey := c.GetHeader("X-API-Key")

		// Use constant time comparison to prevent timing attacks
		if subtle.ConstantTimeCompare([]byte(apiKey), []byte(token)) != 1 {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"code":    http.StatusUnauthorized,
				"message": "Invalid API key",
			})
			return
		}

		c.Next()
	}
}
