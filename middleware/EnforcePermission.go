package middleware

import (
	"backendschool/model"
	"net/http"

	"github.com/gin-gonic/gin"
)

// EnforcePermission vérifie si le staff connecté possède l'opérateur requis
func EnforcePermission(requiredOperator string) gin.HandlerFunc {
	return func(c *gin.Context) {
		db := GetDB(c)

		// En supposant que ton middleware d'authentification JWT précédent
		// a injecté l'ID du staff connecté dans le contexte sous "userID"
		userID := c.GetUint("userID")

		var staff model.Staff
		// On charge le staff et les opérateurs de son groupe en une seule jointure optimisée (Preload)
		err := db.Preload("Group.Operators").First(&staff, userID).Error
		if err != nil || staff.Group == nil {
			c.JSON(http.StatusForbidden, gin.H{"error": "Accès refusé. Aucun rôle attribué."})
			c.Abort()
			return
		}

		// On vérifie si l'opérateur requis est présent dans la liste
		hasPermission := false
		for _, op := range staff.Group.Operators {
			if op.ID == requiredOperator {
				hasPermission = true
				break
			}
		}

		if !hasPermission {
			c.JSON(http.StatusForbidden, gin.H{"error": "Vous n'avez pas l'autorisation d'effectuer cette action"})
			c.Abort()
			return
		}

		c.Next()
	}
}
