package controllers

import (
	"fmt"
	"net/http"
	"github.com/gin-gonic/gin" 
	"backendschool/middleware"
)

type InscriptionReportStatus struct {
	InscriptionID uint    `json:"inscription_id"`
	FirstName     string  `json:"first_name"`
	LastName      string  `json:"last_name"`
	ClassName     string  `json:"class_name"`
	AmountPaid    float64 `json:"amount_paid"`
	Status        string  `json:"status"` // "Payé", "Partiel", "Non Payé" selon ta logique
}

// GET /api/v1/inscriptions/report?academic_year=2026-2026&class_id=2
func GetInscriptionsReport(c *gin.Context) {
	db := middleware.GetDB(c)
	schema, exists := c.Get("school_schema")
	if !exists {
		schema = "school_espoir"
	}

	academicYear := c.Query("academic_year_id") // Reçoit "2026-2026"
	classID := c.Query("class_id")

	if academicYear == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "L'année académique est requise"})
		return
	}

	var reports []InscriptionReportStatus

	// Note : On récupère les frais directement liés à la table inscriptions (ex: i.inscription_fee_paid)
	// Ajuste le nom de la colonne i.amount_paid ou i.fee_paid selon ta structure réelle
	query := fmt.Sprintf(`
		SELECT 
			i.id as inscription_id,
			s.first_name,
			s.last_name,
			c.name as class_name,
			COALESCE(i.custom_inscription_fee, 0) as amount_paid, 
			CASE 
				WHEN COALESCE(i.custom_inscription_fee, 0) > 0 THEN 'PAYÉ'
				ELSE 'NON PAYÉ'
			END as status
		FROM %s.inscriptions i
		JOIN %s.students s ON i.student_id = s.id
		JOIN %s.classes c ON i.class_id = c.id
		WHERE i.academic_year = ?
	`, schema, schema, schema)

	var args []interface{}
	args = append(args, academicYear)

	if classID != "" {
		query += " AND i.class_id = ?"
		args = append(args, classID)
	}

	query += " ORDER BY c.name, s.last_name, s.first_name"

	if err := db.Debug().Raw(query, args...).Scan(&reports).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur lors de la génération du rapport: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, reports)
}