package middleware

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

func RequirePermission(permissionCode string) gin.HandlerFunc {
	return func(c *gin.Context) {
		db := GetDB(c)
		schema, _ := c.Get("school_schema")
		userID, exists := c.Get("user_id") // Récupéré du JWT Token

		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Utilisateur non authentifié"})
			c.Abort()
			return
		}

		// Vérifier si le rôle de l'utilisateur détient la permission requise
		var count int64
		query := fmt.Sprintf(`
			SELECT count(*) 
			FROM %s.users u
			JOIN %s.role_permissions rp ON rp.role_id = u.role_id
			JOIN %s.permissions p ON p.id = rp.permission_id
			WHERE u.id = ? AND p.code = ?
		`, schema, schema, schema)

		db.Raw(query, userID, permissionCode).Scan(&count)

		if count == 0 {
			c.JSON(http.StatusForbidden, gin.H{"error": "Accès refusé : permission insuffisante"})
			c.Abort()
			return
		}

		c.Next()
	}
}
