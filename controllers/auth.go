package controllers

import (
	"backendschool/service"
	"net/http"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type LoginInput struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

// POST /api/v1/auth/login
func Login(globalDB *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var input LoginInput
		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Données invalides"})
			return
		}

		// 1. Recherche globale du tenant associé à l'adresse email (Schéma PUBLIC)
		type UserTenantMapping struct {
			ID           uint
			Email        string
			PasswordHash string `gorm:"column:password_hash"`
			TenantID     string `gorm:"column:tenant_id"` // ex: "espoir", "excellence"
			StaffID      uint   `gorm:"column:staff_id"`  // ID de l'utilisateur dans son schéma respectif
		}

		var mapping UserTenantMapping
		// On cherche dans la table centrale du schéma public
		err := globalDB.Table("public.users_tenants").Where("email = ?", input.Email).First(&mapping).Error
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Identifiants incorrects (Email introuvable)"})
			return
		}

		// 2. Vérification du mot de passe crypté avec Bcrypt
		err = bcrypt.CompareHashAndPassword([]byte(mapping.PasswordHash), []byte(input.Password))
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Identifiants incorrects (Mot de passe erroné)"})
			return
		}

		// 3. Génération du Jeton JWT contenant le TenantID
		token, err := service.GenerateToken(mapping.StaffID, mapping.Email, mapping.TenantID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur lors de la génération du token"})
			return
		}

		// 4. Réponse au Front Next.js
		c.JSON(http.StatusOK, gin.H{
			"message":   "Connexion réussie",
			"token":     token,
			"tenant_id": mapping.TenantID, // Utile pour stocker dans les cookies ou le context Next.js
		})
	}
}
