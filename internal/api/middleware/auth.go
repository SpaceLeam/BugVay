package middleware

import (
	"crypto/subtle"
	"net/http"

	"github.com/gin-gonic/gin"
)

// AuthMiddleware requires requests to have a valid X-API-Key header
func AuthMiddleware(token string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// If token is not set, we don't want to fail open.
		// However, in development if it's not set in env, it defaults to "dev-token-change-me"
		// If someone explicitly sets it to empty string, that's bad configuration.
		if token == "" {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "Server authentication not configured"})
			return
		}

		apiKey := c.GetHeader("X-API-Key")
		if apiKey == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "API key required"})
			return
		}

		// ConstantTimeCompare returns 1 if the two slices are equal
		if subtle.ConstantTimeCompare([]byte(apiKey), []byte(token)) != 1 {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Invalid API key"})
			return
		}

		c.Next()
	}
}
