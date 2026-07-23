package middleware

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// TenantDatabaseInject injecte une instance GORM configurée pour le schéma de l'école
func TenantDatabaseInject(globalDB *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantID := c.GetHeader("X-Tenant-ID")
		if tenantID == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "En-tête X-Tenant-ID manquant"})
			c.Abort()
			return
		}

		// On définit le nom du schéma (ex: school_espoir)
		schemaName := fmt.Sprintf("school_%s", tenantID)

		// Pour garantir l'isolation complète et éviter les mélanges dans le pool de connexions,
		// on démarre une transaction pour cette requête HTTP spécifique.
		tx := globalDB.Begin()
		fmt.Println("Transaction started for schema:", schemaName)
		// On force PostgreSQL à utiliser ce schéma pour la transaction en cours
		if err := tx.Exec(fmt.Sprintf("SET search_path TO %s", schemaName)).Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Impossible de charger les données de l'établissement"})
			c.Abort()
			return
		}

		// On stocke la transaction configurée dans le contexte de Gin
		c.Set("db", tx)

		c.Next()

		// Une fois la requête traitée par le handler, on valide ou on annule la transaction
		if c.Writer.Status() >= 400 {
			tx.Rollback()
		} else {
			tx.Commit()
		}
	}
}

// GetDB est une fonction helper pour récupérer proprement la DB dans tes contrôleurs
func GetDB(c *gin.Context) *gorm.DB {
	return c.MustGet("db").(*gorm.DB)
}
