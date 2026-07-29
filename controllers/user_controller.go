package controllers

import (
	"backendschool/middleware"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

// CreateUserDTO structure les données envoyées par le formulaire Next.js
type CreateUserDTO struct {
	Username string `json:"username" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
	FullName string `json:"full_name" binding:"required"`
	Password string `json:"password" binding:"required,min=6"`
	RoleID   uint   `json:"role_id" binding:"required"`
	Role     string `json:"role" binding:"required"`
	TenantId string `json:"tenant_id"`
}

// UpdateUserDTO permet de modifier le rôle ou le mot de passe
type UpdateUserDTO struct {
	FullName string `json:"full_name"`
	Role     string `json:"role"`
	Password string `json:"password"` // Optionnel : uniquement si on souhaite modifier le mot de passe
}

// UserResponse évite de renvoyer le hash du mot de passe
type UserResponse struct {
	ID       uint   `json:"id"`
	Username string `json:"username"`
	Email    string `json:"email"`
	FullName string `json:"full_name"`
	RoleID   uint   `json:"role_id"`
	RoleName string `json:"role_name"`
}

// CreateUser crée un nouvel utilisateur pour le schéma de l'école active
// POST /api/v1/users
func CreateUser(c *gin.Context) {
	db := middleware.GetDB(c)
	schema, exists := c.Get("school_schema")
	if !exists || schema == nil || schema == "" {
		schema = "school_espoir"
	}

	var dto CreateUserDTO
	if err := c.ShouldBindJSON(&dto); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Données invalides : " + err.Error()})
		return
	}

	// 1. Chiffrer le mot de passe avec bcrypt
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(dto.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur lors du hachage du mot de passe"})
		return
	}

	// 2. Insérer l'utilisateur dans le schéma tenant
	/*insertQuery := fmt.Sprintf(`
		INSERT INTO %s.users (username, email, full_name, password_hash, role_id,role, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?,?, NOW(), NOW())
		RETURNING id
	`, schema)*/
	insertQuery := fmt.Sprintf(`
    INSERT INTO %s.users (username, email, full_name, password_hash, role_id, tenant_id,role,created_at, updated_at) 
    VALUES (?, ?, ?, ?, ?, ?, ?,NOW(), NOW())
    RETURNING id
`, schema)
	var newUserID uint
	err = db.Raw(
		insertQuery,
		dto.Username,
		dto.Email,
		dto.FullName,
		string(hashedPassword),
		dto.RoleID, // correspond à role_id
		dto.TenantId,
		dto.Role, // correspond à role
	).Scan(&newUserID).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur lors de la création (email ou nom d'utilisateur déjà existant)"})
		return
	}
	/*
		var newUserID uint
		err = db.Raw(insertQuery, dto.Username, dto.Email, dto.FullName, string(hashedPassword), dto.Role, dto.RoleID).Scan(&newUserID).Error
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur lors de la création (email ou nom d'utilisateur déjà existant)"})
			return
		}
	*/
	c.JSON(http.StatusCreated, gin.H{
		"message": "Utilisateur créé avec succès",
		"user_id": newUserID,
	})
}

// GetUsers liste tous les utilisateurs enregistrés pour l'école
// GET /api/v1/users
func GetUsers(c *gin.Context) {
	db := middleware.GetDB(c)
	schema, exists := c.Get("school_schema")
	if !exists || schema == nil || schema == "" {
		schema = "school_espoir"
	}

	var users []UserResponse
	query := fmt.Sprintf(`
		SELECT u.id, u.username, u.email, u.full_name, u.role_id, u.role,COALESCE(r.name, 'Sans rôle') AS role_name
		FROM %s.users u
		LEFT JOIN %s.roles r ON r.name = u.role
		ORDER BY u.id DESC
	`, schema, schema)

	if err := db.Raw(query).Scan(&users).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Impossible de charger les utilisateurs"})
		return
	}

	c.JSON(http.StatusOK, users)
}

// UpdateUser modifie le rôle ou d'autres informations d'un utilisateur
// PUT /api/v1/users/:id
func UpdateUser(c *gin.Context) {
	db := middleware.GetDB(c)
	schema, exists := c.Get("school_schema")
	if !exists || schema == nil || schema == "" {
		schema = "school_espoir"
	}
	userID := c.Param("id")

	var dto UpdateUserDTO
	if err := c.ShouldBindJSON(&dto); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Si un nouveau mot de passe est fourni, le chiffrer
	if dto.Password != "" {
		hashed, err := bcrypt.GenerateFromPassword([]byte(dto.Password), bcrypt.DefaultCost)
		if err == nil {
			updatePwdQuery := fmt.Sprintf("UPDATE %s.users SET password = ? WHERE id = ?", schema)
			db.Exec(updatePwdQuery, string(hashed), userID)
		}
	}

	updateQuery := fmt.Sprintf(`
		UPDATE %s.users 
		SET full_name = COALESCE(NULLIF(?, ''), full_name),
			role = COALESCE(NULLIF(?, ''), role),
		    updated_at = NOW()
		WHERE id = ?
	`, schema)

	if err := db.Exec(updateQuery, dto.FullName, dto.Role, userID).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur lors de la mise à jour"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Utilisateur mis à jour avec succès"})
}

// DeleteUser supprime un utilisateur de l'établissement
// DELETE /api/v1/users/:id
func DeleteUser(c *gin.Context) {
	db := middleware.GetDB(c)
	schema, exists := c.Get("school_schema")
	if !exists || schema == nil || schema == "" {
		schema = "school_espoir"
	}
	userID := c.Param("id")

	query := fmt.Sprintf("DELETE FROM %s.users WHERE id = ?", schema)
	if err := db.Exec(query, userID).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Impossible de supprimer cet utilisateur"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Utilisateur supprimé"})
}
