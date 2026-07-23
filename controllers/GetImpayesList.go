package controllers

import (
	"backendschool/middleware"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

// Structure pour formater la réponse de l'élève impayé
type ImpayeResult struct {
	StudentID      uint    `json:"student_id"`
	FirstName      string  `json:"first_name"`
	LastName       string  `json:"last_name"`
	ClassName      string  `json:"class_name"`
	ParentName     string  `json:"parent_name"`
	ParentPhone    string  `json:"parent_phone"`
	MonthlyFee     float64 `json:"monthly_fee"`    // Le tarif applicable à cet élève (normal ou réduit)
	TotalDû        float64 `json:"total_due"`      // Ce qu'il aurait dû payer jusqu'à présent
	TotalPayé      float64 `json:"total_paid"`     // Ce qu'il a réellement payé
	MontantArriéré float64 `json:"amount_overdue"` // Le montant de la dette (TotalDû - TotalPayé)
}

func GetImpayesList(c *gin.Context) {
	db := middleware.GetDB(c)

	// 1. Récupérer l'année académique depuis les paramètres de recherche (Query Param)
	// Exemple : /api/v1/students/impayes?year=2025-2026
	academicYear := c.Query("year")
	if academicYear == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Le paramètre 'year' (année académique) est obligatoire"})
		return
	}

	// 2. Déterminer le nombre de mois de scolarité écoulés à facturer.
	// Dans la plupart des systèmes scolaires (comme au Sénégal), l'année commence en Octobre (mois 10).
	// On peut aussi simplement passer un paramètre `months_elapsed` depuis Next.js pour plus de flexibilité.
	monthsElapsedParam := c.DefaultQuery("months_elapsed", "0")
	monthsElapsed, err := strconv.Atoi(monthsElapsedParam)

	// Si non spécifié, on calcule par défaut par rapport à la date du jour (ex: Octobre à Juillet)
	if err != nil || monthsElapsed == 0 {
		now := time.Now()
		startMonth := 10 // Octobre
		currentMonth := int(now.Month())

		if currentMonth >= startMonth {
			monthsElapsed = (currentMonth - startMonth) + 1
		} else {
			monthsElapsed = (12 - startMonth) + currentMonth + 1
		}
		// Sécurité pour ne pas dépasser les 10 mois réglementaires d'une année scolaire
		if monthsElapsed > 10 {
			monthsElapsed = 10
		}
	}

	var impayes []ImpayeResult

	// 3. Requête SQL brute ultra-performante exécutée via GORM.
	// Elle fait la jointure entre l'inscription, l'élève, sa classe et calcule la somme de ses paiements de type 'MONTHLY_FEE'.
	query := `
		SELECT 
			s.id AS student_id,
			s.first_name,
			s.last_name,
			c.name AS class_name,
			s.parent_name,
			s.parent_phone,
			-- Choix du tarif : tarif personnalisé (bourse) si présent, sinon tarif de base de la classe
			COALESCE(i.custom_monthly_fee, c.base_monthly_fee) AS monthly_fee,
			-- Total dû jusqu'à aujourd'hui
			(COALESCE(i.custom_monthly_fee, c.base_monthly_fee) * ?) AS total_dû,
			-- Somme de tous les versements pour les mensualités
			COALESCE(SUM(p.amount_paid), 0) AS total_payé,
			-- Calcul du reste à payer
			((COALESCE(i.custom_monthly_fee, c.base_monthly_fee) * ?) - COALESCE(SUM(p.amount_paid), 0)) AS montant_arriéré
		FROM inscriptions i
		JOIN students s ON s.id = i.student_id
		JOIN classes c ON c.id = i.class_id
		LEFT JOIN student_payments p ON p.inscription_id = i.id AND p.payment_type = 'MONTHLY_FEE'
		WHERE i.academic_year = ? AND i.status = 'ACTIVE'
		GROUP BY s.id, s.first_name, s.last_name, c.name, s.parent_name, s.parent_phone, i.custom_monthly_fee, c.base_monthly_fee
		HAVING ((COALESCE(i.custom_monthly_fee, c.base_monthly_fee) * ?) - COALESCE(SUM(p.amount_paid), 0)) > 0
		ORDER BY montant_arriéré DESC
	`

	// Exécution de la requête avec les arguments (monthsElapsed injecté aux emplacements des '?')
	err = db.Raw(query, monthsElapsed, monthsElapsed, academicYear, monthsElapsed).Scan(&impayes).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur lors du calcul des impayés : " + err.Error()})
		return
	}

	// 4. Calculer une statistique globale rapide pour le front-end
	var globalMissingAmount float64
	for _, item := range impayes {
		globalMissingAmount += item.MontantArriéré
	}

	// 5. Envoi de la réponse
	c.JSON(http.StatusOK, gin.H{
		"academic_year":       academicYear,
		"months_billed":       monthsElapsed,
		"total_students_debt": len(impayes),
		"total_money_outside": globalMissingAmount,
		"students":            impayes,
	})
}
