package controllers

import (
	"backendschool/middleware"
	"backendschool/model"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

type PaymentInput struct {
	InscriptionID uint    `json:"inscription_id" binding:"required"`
	CashAccountID uint    `json:"cash_account_id" binding:"required"`
	PaymentType   string  `json:"payment_type" binding:"required"` // 'MONTHLY_FEE', 'INSCRIPTION'
	MonthNumber   *int    `json:"month_number"`
	AmountPaid    float64 `json:"amount_paid" binding:"required,gt=0"`
	PaymentMethod string  `json:"payment_method" binding:"required"` // 'CASH', 'WAVE'
	Reference     string  `json:"reference_number"`
	CollectedBy   uint    `json:"collected_by" binding:"required"`
	Notes         string  `json:"notes"`
	AcademicYear  string  `json:"academic_year" binding:"required"` // Ex: "2026-2027"
	Operateur     string  `json:"operateur"`
}

func CreateStudentPayment(c *gin.Context) {
	db := middleware.GetDB(c)
	var input PaymentInput

	// 1. On récupère d'abord le Body JSON envoyé par le Front
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 2. Récupérer le nom du schéma de l'école depuis le contexte
	schema, exists := c.Get("school_schema")
	if !exists {
		schema = "school_espoir" // Fallback par défaut
	}
	// VÉRIFICATION DE LA CAISSE (BLOCAGE SI DÉJÀ CLÔTURÉE)
	// -------------------------------------------------------------
	closed, error := IsCashClosed(db, schema.(string), input.AcademicYear)
	if error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Impossible de vérifier le statut de la caisse"})
		return
	}
	if closed {
		c.JSON(http.StatusForbidden, gin.H{
			"error": "La caisse de cette journée est déjà clôturée. Impossible d'effectuer un versement ou une inscription pour le moment.",
		})
		return
	}
	// 3. Récupérer le compte caisse concerné dans le bon schéma
	targetCashTable := fmt.Sprintf("%s.cash_accounts", schema)
	var account model.CashAccount
	if err := db.Table(targetCashTable).Where("id = ?", input.CashAccountID).First(&account).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": fmt.Sprintf("Compte de caisse introuvable dans %s", targetCashTable)})
		return
	}

	// 4. Préparer et insérer l'enregistrement du paiement (AVEC cash_account_id)
	// On crée une map pour récupérer l'ID généré via scan
	newPaymentData := map[string]interface{}{
		"inscription_id":  input.InscriptionID,
		"cash_account_id": input.CashAccountID, // Désormais inclus et suivi en base !
		"month_number":    input.MonthNumber,
		"amount_paid":     input.AmountPaid,
		"payment_method":  input.PaymentMethod,
		"received_by":     fmt.Sprintf("User ID: %d", input.CollectedBy),
		"notes":           input.Notes,
		"academic_year":   input.AcademicYear,
	}

	var createdPayment struct {
		ID uint
	}

	// Insertion et récupération de l'ID généré par PostgreSQL (.Scan)
	err := db.Table(fmt.Sprintf("%s.payments", schema)).
		Create(newPaymentData).
		Select("id").
		Scan(&createdPayment).Error

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur lors de la création du paiement: " + err.Error()})
		return
	}

	// 5. Mettre à jour UNIQUEMENT le solde de la caisse (Évite l'erreur updated_at)
	previousBalance := account.Balance
	newBalance := account.Balance + input.AmountPaid

	errUpdate := db.Table(targetCashTable).
		Where("id = ?", account.ID).
		Update("balance", newBalance).Error

	if errUpdate != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur lors de la mise à jour du solde de la caisse"})
		return
	}

	account.Balance = newBalance

	// 6. Écrire dans l'historique des flux (Audit log)
	errLog := db.Table(fmt.Sprintf("%s.cash_transactions_log", schema)).
		Create(map[string]interface{}{
			"cash_account_id":    account.ID,
			"transaction_type":   "DEBIT",
			"amount":             input.AmountPaid,
			"previous_balance":   previousBalance,
			"new_balance":        account.Balance,
			"related_payment_id": createdPayment.ID, // Lié proprement grâce au scan de l'étape 4
			"description":        "Encaissement scolarité",
		}).Error

	if errLog != nil {
		fmt.Println("Erreur lors de la création de l'audit log:", errLog.Error())
	}

	c.JSON(http.StatusCreated, gin.H{
		"message":     "Paiement enregistré avec succès",
		"payment_id":  createdPayment.ID,
		"new_balance": account.Balance,
	})
}

// --- Structure pour renvoyer le statut global par mois ---
type MonthStatus struct {
	MonthNumber int     `json:"month_number"`
	MonthName   string  `json:"month_name"`
	TotalPaid   float64 `json:"total_paid"`
}

// --- Récupérer la situation financière de l'élève ---
// GET /api/v1/payments/student/:inscription_id
func GetStudentPaymentsStatus(c *gin.Context) {
	db := middleware.GetDB(c)
	inscriptionID := c.Param("inscription_id")

	schema, exists := c.Get("school_schema")
	if !exists {
		schema = "school_espoir"
	}

	months := []struct {
		Number int
		Name   string
	}{
		{1, "Octobre"}, {2, "Novembre"}, {3, "Décembre"},
		{4, "Janvier"}, {5, "Février"}, {6, "Mars"},
		{7, "Avril"}, {8, "Mai"}, {9, "Juin"},
	}

	type MonthlySum struct {
		MonthNumber int     `json:"month_number"`
		SumPaid     float64 `json:"sum_paid"`
	}
	var sums []MonthlySum

	// Requête SQL adaptée au schéma dynamique
	query := fmt.Sprintf(`
		SELECT month_number, SUM(amount_paid) as sum_paid 
		FROM %s.payments 
		WHERE inscription_id = ? 
		GROUP BY month_number`, schema)

	if err := db.Raw(query, inscriptionID).Scan(&sums).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Impossible de charger l'état des paiements"})
		return
	}

	var finalStatus []MonthStatus
	for _, m := range months {
		var totalPaid float64 = 0
		for _, s := range sums {
			if s.MonthNumber == m.Number {
				totalPaid = s.SumPaid
				break
			}
		}
		finalStatus = append(finalStatus, MonthStatus{
			MonthNumber: m.Number,
			MonthName:   m.Name,
			TotalPaid:   totalPaid,
		})
	}

	c.JSON(http.StatusOK, finalStatus)
}

type StudentReportStatus struct {
	InscriptionID uint    `json:"inscription_id"`
	FirstName     string  `json:"first_name"`
	LastName      string  `json:"last_name"`
	ClassName     string  `json:"class_name"`
	AmountPaid    float64 `json:"amount_paid"`
	IsPaid        bool    `json:"is_paid"`
}

// GET /api/v1/payments/report?academic_year_id=1&month_number=1&class_id=2
func GetPaymentsReport(c *gin.Context) {
	db := middleware.GetDB(c)

	schema, exists := c.Get("school_schema")
	if !exists {
		schema = "school_espoir"
	}

	academicYearID := c.Query("academic_year_id")
	monthNumber := c.Query("month_number")
	classID := c.Query("class_id")

	if academicYearID == "" || monthNumber == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "academic_year_id et month_number sont requis"})
		return
	}

	var reports []StudentReportStatus

	// Construction de la requête SQL dynamique multi-tenant
	// On fait un LEFT JOIN entre les inscriptions/élèves et les paiements effectués sur ce mois spécifique
	query := fmt.Sprintf(`
		SELECT 
			i.id as inscription_id,
			s.first_name,
			s.last_name,
			c.name as class_name,
			COALESCE(SUM(p.amount_paid), 0) as amount_paid,
			CASE 
				WHEN COALESCE(SUM(p.amount_paid), 0) > 0 THEN true 
				ELSE false 
			END as is_paid
		FROM %s.inscriptions i
		JOIN %s.students s ON i.student_id = s.id
		JOIN %s.classes c ON i.class_id = c.id
		LEFT JOIN %s.payments p ON p.inscription_id = i.id AND p.month_number = ?
		WHERE i.academic_year= ?
	`, schema, schema, schema, schema)

	// Filtrer par classe si le paramètre est fourni
	var args []interface{}
	args = append(args, monthNumber, academicYearID)

	if classID != "" {
		query += " AND i.class_id = ?"
		args = append(args, classID)
	}

	query += " GROUP BY i.id, s.first_name, s.last_name, c.name ORDER BY c.name, s.last_name, s.first_name"

	if err := db.Raw(query, args...).Scan(&reports).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur lors de la génération du rapport: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, reports)
}
