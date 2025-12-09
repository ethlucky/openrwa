package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Authorization header required"})
			return
		}

		tokenString := strings.TrimPrefix(authHeader, "Bearer ")
		if tokenString == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Bearer token required"})
			return
		}

		// TODO: Verify Privy JWT token here using public key
		// For MVP, we assume any token starting with "mock-" is valid
		// and the suffix is the wallet address
		if strings.HasPrefix(tokenString, "mock-") {
			walletAddress := strings.TrimPrefix(tokenString, "mock-")
			c.Set("wallet_address", walletAddress)
			c.Next()
			return
		}

		// Real verification logic would go here
		
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Invalid token"})
	}
}
