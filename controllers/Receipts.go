package controllers

import (
	"backendschool/middleware"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

type Receipt struct {
	ID           uint    `json:"id" gorm:"primaryKey"`
	AcademicYear string  `json:"academic_year"`
	Category     string  `json:"category"` // "VENTE_UNIFORME", "LOCATION", "AUTRE"
	Title        string  `json:"title"`
	Amount       float64 `json:"amount"`
	Payer        string  `json:"payer"`
	Description  string  `json:"description"`
	CreatedBy    string  `json:"created_by"`
	CreatedAt    string  `json:"created_at" gorm:"->"`
}

// POST /api/v1/receipts/create
func CreateReceipt(c *gin.Context) {
	db := middleware.GetDB(c)
	schema, exists := c.Get("school_schema")
	if !exists || schema == nil || schema == "" {
		schema = "school_espoir"
	}

	var req Receipt
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userLogin, exists := c.Get("user_email")
	if exists && userLogin != nil {
		req.CreatedBy = fmt.Sprintf("%v", userLogin)
	} else {
		req.CreatedBy = "Utilisateur"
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
	targetTable := fmt.Sprintf("%s.receipts", schema)
	if err := db.Table(targetTable).Create(&req).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, req)
}

// GET /api/v1/receipts/history
func GetReceiptsHistory(c *gin.Context) {
	db := middleware.GetDB(c)
	schema, _ := c.Get("school_schema")
	if schema == nil || schema == "" {
		schema = "school_espoir"
	}

	academicYear := c.Query("academic_year")
	category := c.Query("category")

	var receipts []Receipt
	targetTable := fmt.Sprintf("%s.receipts", schema)

	tx := db.Table(targetTable).Where("academic_year = ?", academicYear)

	if category != "" {
		tx = tx.Where("category = ?", category)
	}

	if err := tx.Debug().Order("id DESC").Find(&receipts).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, receipts)
}

// DELETE /api/v1/receipts/:id
func DeleteReceipt(c *gin.Context) {
	db := middleware.GetDB(c)
	schema, _ := c.Get("school_schema")
	if schema == nil || schema == "" {
		schema = "school_espoir"
	}

	id := c.Param("id")
	targetTable := fmt.Sprintf("%s.receipts", schema)

	if err := db.Table(targetTable).Where("id = ?", id).Delete(&Receipt{}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur lors de la suppression"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Recette supprimée avec succès"})
}
