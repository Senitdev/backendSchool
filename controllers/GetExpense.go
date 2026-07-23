package controllers

import (
	"backendschool/middleware"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

type Expense struct {
	ID           uint    `json:"id" gorm:"primaryKey"`
	AcademicYear string  `json:"academic_year"`
	Category     string  `json:"category"` // "STANDARD" ou "PERSONNEL"
	Title        string  `json:"title"`
	Amount       float64 `json:"amount"`
	Beneficiary  string  `json:"beneficiary"`
	Description  string  `json:"description"`
	CreatedBy    string  `json:"created_by"`           // Trabaçilité
	CreatedAt    string  `json:"created_at" gorm:"->"` // Lecture seule pour le mapping auto
}

// POST /api/v1/expenses/create
func CreateExpense(c *gin.Context) {
	db := middleware.GetDB(c)
	// 🔥 CORRECTION ICI : Sécuriser la récupération du schéma
	schema, exists := c.Get("school_schema")
	if !exists || schema == nil || schema == "" {
		schema = "school_espoir" // Ton schéma par défaut si le middleware fait défaut
	}
	var req Expense
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	// VÉRIFICATION DE LA CAISSE (BLOCAGE SI DÉJÀ CLÔTURÉE)
	// -------------------------------------------------------------
	closed, err := IsCashClosed(db, schema.(string), req.AcademicYear)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Impossible de vérifier le statut de la caisse"})
		return
	}
	if closed {
		c.JSON(http.StatusForbidden, gin.H{
			"error": "La caisse de cette journée est déjà clôturée. Impossible d'effectuer un versement ou une inscription pour le moment.",
		})
		return
	}
	targetTable := fmt.Sprintf("%s.expenses", schema)
	if err := db.Table(targetTable).Create(&req).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Impossible d'enregistrer la dépense"})
		return
	}

	c.JSON(http.StatusOK, req)
}

// GET /api/v1/expenses/history?academic_year=2026-2026&category=
func GetExpensesHistory(c *gin.Context) {
	db := middleware.GetDB(c)
	schema, exists := c.Get("school_schema")
	if !exists || schema == nil || schema == "" {
		schema = "school_espoir" // Ton schéma par défaut si le middleware fait défaut
	}
	academicYear := c.Query("academic_year")
	category := c.Query("category")

	var expenses []Expense
	targetTable := fmt.Sprintf("%s.expenses", schema)

	tx := db.Table(targetTable).Where("academic_year = ?", academicYear)

	if category != "" {
		tx = tx.Where("category = ?", category)
	}

	if err := tx.Order("id DESC").Table(targetTable).Find(&expenses).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, expenses)
}

// DELETE /api/v1/expenses/:id
func DeleteExpense(c *gin.Context) {
	db := middleware.GetDB(c)
	schema, _ := c.Get("school_schema")
	if schema == nil || schema == "" {
		schema = "school_espoir"
	}
	id := c.Param("id")
	targetTable := fmt.Sprintf("%s.expenses", schema)
	// VÉRIFICATION DE LA CAISSE (BLOCAGE SI DÉJÀ CLÔTURÉE)

	if err := db.Table(targetTable).Where("id = ?", id).Delete(&Expense{}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur lors de la suppression"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Dépense supprimée avec succès"})
}
