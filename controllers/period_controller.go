package controllers

import (
	"backendschool/middleware"
	"backendschool/model"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

// CreatePeriod - POST /api/periods
// Ajoute une nouvelle période (Semestre/Trimestre) pour une année académique
func CreatePeriod(c *gin.Context) {
	db := middleware.GetDB(c)
	schema, _ := c.Get("school_schema")
	if schema == nil || schema == "" {
		schema = "school_espoir"
	}

	var input struct {
		Libelle      string    `json:"libelle" binding:"required"`
		AcademicYear string    `json:"academic_year" binding:"required"`
		StartDate    time.Time `json:"start_date"`
		EndDate      time.Time `json:"end_date"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	period := model.Period{
		Libelle:      input.Libelle,
		AcademicYear: input.AcademicYear,
		StartDate:    input.StartDate,
		EndDate:      input.EndDate,
		IsLocked:     false,
	}

	periodTableName := fmt.Sprintf("%s.periods", schema)
	if err := db.Table(periodTableName).Create(&period).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Impossible de créer la période (doublon potentiel ou erreur bdd)"})
		return
	}

	c.JSON(http.StatusCreated, period)
}

// UpdatePeriod - PUT /api/periods/:id
// Modifie une période existante ou change son statut de verrouillage (is_locked)
func UpdatePeriod(c *gin.Context) {
	db := middleware.GetDB(c)
	schema, _ := c.Get("school_schema")
	if schema == nil || schema == "" {
		schema = "school_espoir"
	}

	idStr := c.Param("id")
	periodID, err := strconv.Atoi(idStr)
	if err != nil || periodID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID de période manquant ou invalide"})
		return
	}

	periodTableName := fmt.Sprintf("%s.periods", schema)
	var period model.Period

	// Recherche de la période existante
	if err := db.Table(periodTableName).First(&period, periodID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Période introuvable"})
		return
	}

	var input struct {
		Libelle      string     `json:"libelle"`
		AcademicYear string     `json:"academic_year"`
		StartDate    *time.Time `json:"start_date"`
		EndDate      *time.Time `json:"end_date"`
		IsLocked     *bool      `json:"is_locked"` // Pointeur pour intercepter précisément les false
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Mises à jour partielles
	if input.Libelle != "" {
		period.Libelle = input.Libelle
	}
	if input.AcademicYear != "" {
		period.AcademicYear = input.AcademicYear
	}
	if input.StartDate != nil {
		period.StartDate = *input.StartDate
	}
	if input.EndDate != nil {
		period.EndDate = *input.EndDate
	}
	if input.IsLocked != nil {
		period.IsLocked = *input.IsLocked
	}

	if err := db.Table(periodTableName).Save(&period).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur lors de la modification de la période"})
		return
	}

	c.JSON(http.StatusOK, period)
}

// DeletePeriod - DELETE /api/periods/:id
// Supprime une période si son libellé n'est pas déjà utilisé dans les évaluations
func DeletePeriod(c *gin.Context) {
	db := middleware.GetDB(c)
	schema, _ := c.Get("school_schema")
	if schema == nil || schema == "" {
		schema = "school_espoir"
	}

	idStr := c.Param("id")
	periodID, err := strconv.Atoi(idStr)
	if err != nil || periodID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID de période manquant ou invalide"})
		return
	}

	periodTableName := fmt.Sprintf("%s.periods", schema)
	var period model.Period

	// 1. On récupère la période pour connaître son Libelle et son AcademicYear
	if err := db.Table(periodTableName).First(&period, periodID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Période introuvable"})
		return
	}

	// 2. 🛡️ SÉCURITÉ : On vérifie si ce libelle et cette année sont utilisés dans les évaluations
	evalTableName := fmt.Sprintf("%s.evaluations", schema)
	var count int64

	err = db.Table(evalTableName).
		Where("period = ? AND academic_year = ?", period.Libelle, period.AcademicYear).
		Count(&count).Error

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur lors de la vérification des évaluations liées"})
		return
	}

	if count > 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Suppression refusée : ce " + period.Libelle + " est déjà associé à des évaluations existantes.",
		})
		return
	}

	// 3. Si aucun lien trouvé, suppression autorisée
	if err := db.Table(periodTableName).Delete(&model.Period{}, periodID).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur lors de la suppression de la période"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Période supprimée avec succès !"})
}

// GetPeriods - GET /api/periods
// Liste toutes les périodes de l'établissement
func GetPeriods(c *gin.Context) {
	db := middleware.GetDB(c)
	schema, _ := c.Get("school_schema")
	if schema == nil || schema == "" {
		schema = "school_espoir"
	}

	periodTableName := fmt.Sprintf("%s.periods", schema)
	var periods []model.Period

	if err := db.Table(periodTableName).Order("academic_year DESC, id ASC").Find(&periods).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Impossible de charger les périodes"})
		return
	}

	c.JSON(http.StatusOK, periods)
}
