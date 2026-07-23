package controllers

import (
	"backendschool/middleware"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

type DashboardStats struct {
	TotalStudents      int64   `json:"total_students"`
	TotalInscriptions  float64 `json:"total_inscriptions"`
	TotalMensualites   float64 `json:"total_mensualites"`
	TotalOtherReceipts float64 `json:"total_other_receipts"`
	TotalExpenses      float64 `json:"total_expenses"`
	CashBalance        float64 `json:"cash_balance"`
}

// GET /api/v1/dashboard/stats?academic_year=2026-2026
func GetDashboardStats(c *gin.Context) {
	db := middleware.GetDB(c)
	schema, exists := c.Get("school_schema")
	if !exists || schema == nil || schema == "" {
		schema = "school_espoir"
	}

	academicYear := c.Query("academic_year")
	if academicYear == "" {
		academicYear = "2026-2027"
	}

	var stats DashboardStats

	// 1. Nombre d'élèves inscrits (Exemple basé sur une table students ou inscriptions)
	db.Table(fmt.Sprintf("%s.students", schema)).
		Where("academic_year = ? AND status = 'ACTIF'", academicYear).
		Count(&stats.TotalStudents)

	// 2. Somme des Inscriptions perçues
	db.Table(fmt.Sprintf("%s.inscriptions", schema)).Debug(). // À ajuster selon ta table de paiement inscription
									Where("academic_year = ?", academicYear).
									Select("COALESCE(SUM(custom_inscription_fee), 0)").
									Row().Scan(&stats.TotalInscriptions)
	// 5. Somme des Dépenses (Décaissements)
	db.Table(fmt.Sprintf("%s.expenses", schema)).Debug().
		Where("academic_year = ?", academicYear).
		Select("COALESCE(SUM(amount), 0)").
		Row().Scan(&stats.TotalExpenses)
	// 4. Somme des Autres Recettes
	db.Table(fmt.Sprintf("%s.receipts", schema)).
		Where("academic_year = ?", academicYear).
		Select("COALESCE(SUM(amount), 0)").
		Row().Scan(&stats.TotalOtherReceipts)

	// 3. Somme des Mensualités perçues
	db.Table(fmt.Sprintf("%s.payments", schema)).
		Where("academic_year = ?", academicYear).
		Select("COALESCE(SUM(amount_paid), 0)").
		Row().Scan(&stats.TotalMensualites)

	// 6. Calcul du Solde de Caisse (Entrées - Sorties)
	totalEntries := stats.TotalInscriptions + stats.TotalMensualites + stats.TotalOtherReceipts
	stats.CashBalance = totalEntries - stats.TotalExpenses
	fmt.Print("somme mensualite :", stats.TotalExpenses)
	c.JSON(http.StatusOK, stats)
}
