package controllers

import (
	"backendschool/service"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type LoginInput struct {
	Email        string `json:"email" binding:"required,email"`
	Password     string `json:"password" binding:"required"`
	SchoolSchema string `json:"school_schema" binding:"required"` // Ex: "school_espoir" ou "espoir"
}

// UserModel représente la structure de la table utilisateur spécifique à chaque schéma d'école
type UserSchema struct {
	ID           uint   `gorm:"primaryKey" json:"id"`
	Email        string `json:"email"`
	PasswordHash string `gorm:"column:password_hash" json:"-"`
	Role         string `json:"role"` // Ex: "COMPTABLE", "INTENDANT", "ADMIN"
	IsActive     bool   `gorm:"column:is_active" json:"is_active"`
	FirstName    string `gorm:"column:first_name" json:"first_name"`
	LastName     string `gorm:"column:last_name" json:"last_name"`
}

// POST /api/v1/auth/login
func Login(globalDB *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var input LoginInput
		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Données de connexion invalides"})
			return
		}

		// 1. Normalisation du nom de schéma (ex: si l'utilisateur envoie "espoir", on formate "school_espoir")
		schemaName := input.SchoolSchema
		if len(schemaName) < 7 || schemaName[:7] != "school_" {
			schemaName = fmt.Sprintf("school_%s", input.SchoolSchema)
		}

		// 2. Recherche de l'utilisateur directement dans la table du schéma de l'école transmise
		var user UserSchema
		targetTable := fmt.Sprintf("%s.users", schemaName) // Table dynamique : school_espoir.users

		err := globalDB.Table(targetTable).Where("email = ?", input.Email).First(&user).Error
		if err != nil {
			if err == gorm.ErrRecordNotFound {
				c.JSON(http.StatusUnauthorized, gin.H{"error": "Compte introuvable dans cet établissement"})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur lors de l'accès aux données de l'établissement"})
			return
		}

		// 3. Vérification du statut du compte
		if !user.IsActive {
			c.JSON(http.StatusForbidden, gin.H{"error": "Ce compte a été désactivé par l'administration"})
			return
		}

		// 4. Comparaison du mot de passe crypté Bcrypt
		if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(input.Password)); err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Mot de passe incorrect"})
			return
		}

		// 5. Génération du JWT incluant le schéma de l'école (TenantID) et le Rôle réel
		token, err := service.GenerateToken(user.ID, user.Email, schemaName, user.Role)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur lors de la génération du jeton de session"})
			return
		}

		// 6. Réponse complète au Frontend Next.js
		c.JSON(http.StatusOK, gin.H{
			"message":       "Connexion réussie",
			"token":         token,
			"school_schema": schemaName,
			"role":          user.Role,
			"user": gin.H{
				"id":         user.ID,
				"email":      user.Email,
				"first_name": user.FirstName,
				"last_name":  user.LastName,
			},
		})
	}
}
