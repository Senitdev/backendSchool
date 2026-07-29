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
	SourceCash   string  `json:"source_cash" binding:"required"`
	CreatedBy    string  `json:"created_by"`           // Trabaçilité
	CreatedAt    string  `json:"created_at" gorm:"->"` // Lecture seule pour le mapping auto

}

// POST /api/v1/expenses/create
// POST /api/v1/expenses/create
func CreateExpense(c *gin.Context) {
	db := middleware.GetDB(c)
	schema, exists := c.Get("school_schema")
	if !exists || schema == nil || schema == "" {
		schema = "school_espoir"
	}

	var req Expense
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if req.SourceCash == "COMPTABLE" {
		// 1. Vérification de la clôture de journée
		closed, err := IsCashClosed(db, schema.(string), req.AcademicYear)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Impossible de vérifier le statut de la caisse"})
			return
		}
		if closed {
			c.JSON(http.StatusForbidden, gin.H{
				"error": "La caisse de cette journée est déjà clôturée. Impossible d'effectuer une dépense.",
			})
			return
		}
	}
	// 2. Si c'est l'Intendant qui saisit, vérifier le solde de la petite caisse
	if req.SourceCash == "INTENDANCE" {
		currentBalance, err := GetIntendanceCashBalance(db, schema.(string)) // Fonction pour calculer le solde actuel de l'intendant
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur lors de la vérification du solde de caisse"})
			return
		}

		if req.Amount > currentBalance {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": fmt.Sprintf("Solde en caisse intendant insuffisant (Disponible : %.2f CHF)", currentBalance),
			})
			return
		}
	}

	// 3. Enregistrement de la dépense
	targetTable := fmt.Sprintf("%s.expenses", schema)
	if err := db.Table(targetTable).Create(&req).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Impossible d'enregistrer la dépense"})
		return
	}

	c.JSON(http.StatusOK, req)
}

// GET /api/v1/expenses/history?academic_year=2026-2026&category=
// GET /api/v1/expenses/history?academic_year=2025-2026&source_cash=INTENDANCE
func GetExpensesHistory(c *gin.Context) {
	db := middleware.GetDB(c)
	schema, exists := c.Get("school_schema")
	if !exists || schema == nil || schema == "" {
		schema = "school_espoir"
	}
	academicYear := c.Query("academic_year")
	category := c.Query("category")
	sourceCash := c.Query("source_cash") // Ex: "INTENDANCE" ou "COMPTABILITE"
	var expenses []Expense
	targetTable := fmt.Sprintf("%s.expenses", schema)

	tx := db.Table(targetTable).Where("academic_year = ?", academicYear)

	if category != "" {
		tx = tx.Where("category = ?", category)
	}
	if sourceCash != "" {
		tx = tx.Where("source_cash = ?", sourceCash)
	}

	if err := tx.Order("id DESC").Find(&expenses).Error; err != nil {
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
