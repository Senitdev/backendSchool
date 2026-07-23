package middleware

import (
	"backendschool/service"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Jeton d'authentification manquant"})
			c.Abort()
			return
		}

		// Format attendu : "Bearer <token>"
		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Format du header Authorization invalide"})
			c.Abort()
			return
		}

		// Validation du jeton
		claims, err := service.ValidateToken(parts[1])
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Jeton invalide ou expiré"})
			c.Abort()
			return
		}

		// On injecte les claims dans le contexte Gin pour les contrôleurs suivants
		c.Set("userID", claims.UserID)
		c.Set("userEmail", claims.Email)
		c.Set("tenantID", claims.TenantID)

		c.Next()
	}
}
