package controllers

import (
	"backendschool/middleware"
	"backendschool/model"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

// GetRoles retourne la liste simple des rôles disponibles
// GET /api/v1/roles
func GetRoles(c *gin.Context) {
	db := middleware.GetDB(c)
	schema, exists := c.Get("school_schema")
	if !exists || schema == nil || schema == "" {
		schema = "school_espoir"
	}

	var roles []model.Role
	err := db.Table(fmt.Sprintf("%s.roles", schema)).Find(&roles).Error

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Impossible de récupérer la liste des rôles"})
		return
	}

	c.JSON(http.StatusOK, roles)
}

// GetRolePermissions retourne les codes de permissions attribués à un rôle spécifique
// GET /api/v1/roles/:id/permissions
func GetRolePermissions(c *gin.Context) {
	db := middleware.GetDB(c)
	schema, _ := c.Get("school_schema")
	roleID := c.Param("id")

	var permissionCodes []string

	query := fmt.Sprintf(`
		SELECT p.code 
		FROM %s.permissions p
		JOIN %s.role_permissions rp ON rp.permission_id = p.id
		WHERE rp.role_id = ?
	`, schema, schema)

	if err := db.Raw(query, roleID).Scan(&permissionCodes).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur lors de la récupération des permissions du rôle"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"role_id":     roleID,
		"permissions": permissionCodes,
	})
}

// UpdateRolePermissions met à jour les droits d'un rôle (Matrice de droits)
// PUT /api/v1/roles/:id/permissions
func UpdateRolePermissions(c *gin.Context) {
	db := middleware.GetDB(c)
	schema, _ := c.Get("school_schema")
	roleID := c.Param("id")

	var input model.Role
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Début d'une transaction SQL
	tx := db.Begin()

	// 1. Supprimer toutes les anciennes associations pour ce rôle
	deleteQuery := fmt.Sprintf("DELETE FROM %s.role_permissions WHERE role_id = ?", schema)
	if err := tx.Exec(deleteQuery, roleID).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur lors de la réinitialisation des permissions"})
		return
	}

	// 2. Récupérer les IDs des nouvelles permissions basées sur leurs codes
	if len(input.Permissions) > 0 {
		var permissionIDs []uint
		getIDsQuery := fmt.Sprintf("SELECT id FROM %s.permissions WHERE code IN ?", schema)
		if err := tx.Raw(getIDsQuery, input.Permissions).Scan(&permissionIDs).Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Certaines permissions spécifiées sont invalides"})
			return
		}

		// 3. Insérer les nouvelles liaisons
		for _, permID := range permissionIDs {
			insertQuery := fmt.Sprintf("INSERT INTO %s.role_permissions (role_id, permission_id) VALUES (?, ?)", schema)
			if err := tx.Exec(insertQuery, roleID, permID).Error; err != nil {
				tx.Rollback()
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur lors de l'attribution des permissions"})
				return
			}
		}
	}

	tx.Commit()

	c.JSON(http.StatusOK, gin.H{
		"message": "Permissions mises à jour avec succès pour ce rôle",
	})
}
