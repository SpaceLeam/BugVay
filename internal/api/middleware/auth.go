package middleware

import (
	"crypto/subtle"
	"net/http"

	"github.com/gin-gonic/gin"
)

func AuthMiddleware(authToken string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Fail securely if auth token is not configured
		// Ideally this should be checked at startup, but as a defense-in-depth:
		if authToken == "" {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
				"code":    http.StatusInternalServerError,
				"message": "Internal server error",
			})
			return
		}

		apiKey := c.GetHeader("X-API-Key")

		// Use ConstantTimeCompare to prevent timing attacks
		if subtle.ConstantTimeCompare([]byte(apiKey), []byte(authToken)) != 1 {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"code":    http.StatusUnauthorized,
				"message": "Unauthorized",
			})
			return
		}

		c.Next()
	}
}
