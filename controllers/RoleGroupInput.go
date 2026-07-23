// POST /api/v1/roles/groups
package controllers

import (
	"backendschool/middleware"
	"backendschool/model"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type RoleGroupInput struct {
	ID          uint     `json:"id"` // Si fourni, GORM fera une mise à jour (Upsert)
	Name        string   `json:"name" binding:"required"`
	Description string   `json:"description"`
	OperatorIDs []string `json:"operator_ids"` // Tableau d'IDs d'opérateurs cochés (ex: ["student:create", "finance:read"])
}

func SaveRoleGroup(c *gin.Context) {
	db := middleware.GetDB(c)
	var input RoleGroupInput

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 1. Récupérer les entités Operator correspondantes aux IDs reçus
	var operators []model.Operator
	if len(input.OperatorIDs) > 0 {
		if err := db.Where("id IN ?", input.OperatorIDs).Find(&operators).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur lors de la récupération des permissions"})
			return
		}
	}

	// 2. Préparer l'objet RoleGroup
	roleGroup := model.RoleGroup{
		Name:        input.Name,
		Description: input.Description,
		Operators:   operators, // GORM va automatiquement vider et réinsérer les liaisons dans group_operators
	}

	if input.ID != 0 {
		roleGroup.ID = input.ID
		// Pour une mise à jour propre des relations Many-to-Many, on utilise FullSaveAssociations
		if err := db.Session(&gorm.Session{FullSaveAssociations: true}).Save(&roleGroup).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur lors de la mise à jour du groupe"})
			return
		}
	} else {
		if err := db.Create(&roleGroup).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur lors de la création du groupe"})
			return
		}
	}

	c.JSON(http.StatusOK, gin.H{"message": "Groupe de rôles enregistré avec succès", "group": roleGroup})
}
