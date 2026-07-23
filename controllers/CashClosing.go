package controllers

import (
	"backendschool/middleware"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type ClosingStatusResponse struct {
	TheoreticalInscriptions  float64 `json:"theoretical_inscriptions"`
	TheoreticalMensualites   float64 `json:"theoretical_mensualites"`
	TheoreticalOtherReceipts float64 `json:"theoretical_other_receipts"`
	TheoreticalExpenses      float64 `json:"theoretical_expenses"`
	TheoreticalBalance       float64 `json:"theoretical_balance"`
	AlreadyClosed            bool    `json:"already_closed"`
}

type SaveClosingInput struct {
	AcademicYear    string  `json:"academic_year" binding:"required"`
	RealCashCounted float64 `json:"real_cash_counted"`
	ClosedBy        int     `json:"closed_by" binding:"required"`
	Notes           string  `json:"notes"`
	Operateur       string  `json:"operateur"`
}

// 1. GET /api/v1/cash/closing-status?academic_year=2026-2027
func GetCurrentDayStatus(c *gin.Context) {
	db := middleware.GetDB(c)
	schema, exists := c.Get("school_schema")
	if !exists || schema == nil || schema == "" {
		schema = "school_espoir"
	}

	academicYear := c.Query("academic_year")
	if academicYear == "" {
		academicYear = "2026-2027"
	}

	today := time.Now().Format("2006-01-02")

	var response ClosingStatusResponse

	// Vérifier si la journée est déjà clôturée
	var count int64
	db.Table(fmt.Sprintf("%s.cash_closings", schema)).
		Where("academic_year = ? AND closing_date = ?", academicYear, today).
		Count(&count)
	response.AlreadyClosed = count > 0

	// Calculer les entrées du jour (Inscriptions)
	db.Table(fmt.Sprintf("%s.inscriptions", schema)).
		Where("academic_year = ? AND DATE(inscription_date) = ? ", academicYear, today).
		Select("COALESCE(SUM(custom_inscription_fee), 0)").Row().Scan(&response.TheoreticalInscriptions)

	// Calculer les entrées du jour (Mensualités)
	db.Table(fmt.Sprintf("%s.payments", schema)).
		Where("academic_year = ? AND DATE(payment_date) = ?", academicYear, today).
		Select("COALESCE(SUM(amount_paid), 0)").Row().Scan(&response.TheoreticalMensualites)

	// Calculer les entrées du jour (Autres recettes)
	db.Table(fmt.Sprintf("%s.receipts", schema)).
		Where("academic_year = ? AND DATE(created_at) = ?", academicYear, today).
		Select("COALESCE(SUM(amount), 0)").Row().Scan(&response.TheoreticalOtherReceipts)

	// Calculer les dépenses du jour
	db.Table(fmt.Sprintf("%s.expenses", schema)).
		Where("academic_year = ? AND DATE(created_at) = ?", academicYear, today).
		Select("COALESCE(SUM(amount), 0)").Row().Scan(&response.TheoreticalExpenses)

	// Solde Théorique = (Inscriptions + Mensualités + Recettes) - Dépenses
	response.TheoreticalBalance = (response.TheoreticalInscriptions + response.TheoreticalMensualites + response.TheoreticalOtherReceipts) - response.TheoreticalExpenses

	c.JSON(http.StatusOK, response)
}

// 2. POST /api/v1/cash/close
func SaveCashClosing(c *gin.Context) {
	db := middleware.GetDB(c)
	schema, exists := c.Get("school_schema")
	if !exists || schema == nil || schema == "" {
		schema = "school_espoir"
	}

	var input SaveClosingInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	today := time.Now().Format("2006-01-02")

	// Récupérer les valeurs théoriques en base pour sécuriser l'enregistrement
	var theoretical ClosingStatusResponse
	db.Table(fmt.Sprintf("%s.inscriptions", schema)).
		Where("academic_year = ? AND DATE(inscription_date) = ? ", input.AcademicYear, today).
		Select("COALESCE(SUM(custom_inscription_fee), 0)").Row().Scan(&theoretical.TheoreticalInscriptions)

	db.Table(fmt.Sprintf("%s.payments", schema)).
		Where("academic_year = ? AND DATE(payment_date) = ?", input.AcademicYear, today).
		Select("COALESCE(SUM(amount_paid), 0)").Row().Scan(&theoretical.TheoreticalMensualites)

	db.Table(fmt.Sprintf("%s.receipts", schema)).
		Where("academic_year = ? AND DATE(created_at) = ?", input.AcademicYear, today).
		Select("COALESCE(SUM(amount), 0)").Row().Scan(&theoretical.TheoreticalOtherReceipts)

	db.Table(fmt.Sprintf("%s.expenses", schema)).
		Where("academic_year = ? AND DATE(created_at) = ?", input.AcademicYear, today).
		Select("COALESCE(SUM(amount), 0)").Row().Scan(&theoretical.TheoreticalExpenses)

	theoreticalBalance := (theoretical.TheoreticalInscriptions + theoretical.TheoreticalMensualites + theoretical.TheoreticalOtherReceipts) - theoretical.TheoreticalExpenses
	difference := input.RealCashCounted - theoreticalBalance

	// Préparer l'objet d'insertion
	closingData := map[string]interface{}{
		"academic_year":              input.AcademicYear,
		"closing_date":               today,
		"theoretical_inscriptions":   theoretical.TheoreticalInscriptions,
		"theoretical_mensualites":    theoretical.TheoreticalMensualites,
		"theoretical_other_receipts": theoretical.TheoreticalOtherReceipts,
		"theoretical_expenses":       theoretical.TheoreticalExpenses,
		"theoretical_balance":        theoreticalBalance,
		"real_cash_counted":          input.RealCashCounted,
		"difference":                 difference,
		"status":                     "CLOTURE",
		"notes":                      input.Notes,
		"closed_by":                  input.ClosedBy,
		"operateur":                  input.Operateur, // On peut aussi stocker l'ID de l'utilisateur qui a effectué la clôture
	}

	if err := db.Table(fmt.Sprintf("%s.cash_closings", schema)).Create(&closingData).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Impossible d'effectuer la clôture. La journée est peut-être déjà clôturée."})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Caisse clôturée avec succès !",
		"data":    closingData,
	})
}
