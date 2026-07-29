// controllers/cash_controller.go
package controllers

import (
	"backendschool/middleware"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type ClosingStatusResponse2 struct {
	TheoreticalInscriptions  float64                 `json:"theoretical_inscriptions"`
	TheoreticalMensualites   float64                 `json:"theoretical_mensualites"`
	TheoreticalOtherReceipts float64                 `json:"theoretical_other_receipts"`
	TheoreticalExpenses      float64                 `json:"theoretical_expenses"`
	TheoreticalBalance       float64                 `json:"theoretical_balance"`
	AlreadyClosed            bool                    `json:"already_closed"`
	ClosedData               *map[string]interface{} `json:"closed_data,omitempty"` // Pour réimprimer avec les vraies valeurs stockées
}

func GetCurrentDayStatus2(c *gin.Context) {
	db := middleware.GetDB(c)
	schema, exists := c.Get("school_schema")
	if !exists || schema == nil || schema == "" {
		schema = "school_espoir"
	}

	academicYear := c.DefaultQuery("academic_year", "2026-2027")
	today := time.Now().Format("2006-01-02")

	var response ClosingStatusResponse2

	// 1. Vérifier si déjà clôturé et récupérer le rapport enregistré
	var existingClosing map[string]interface{}
	err := db.Table(fmt.Sprintf("%s.cash_closings", schema)).
		Where("academic_year = ? AND closing_date = ?", academicYear, today).
		Take(&existingClosing).Error

	if err == nil {
		response.AlreadyClosed = true
		response.ClosedData = &existingClosing
		// Si déjà clôturé, on renvoie directement les chiffres figés en DB
		response.TheoreticalInscriptions, _ = existingClosing["theoretical_inscriptions"].(float64)
		response.TheoreticalMensualites, _ = existingClosing["theoretical_mensualites"].(float64)
		response.TheoreticalOtherReceipts, _ = existingClosing["theoretical_other_receipts"].(float64)
		response.TheoreticalExpenses, _ = existingClosing["theoretical_expenses"].(float64)
		response.TheoreticalBalance, _ = existingClosing["theoretical_balance"].(float64)

		c.JSON(http.StatusOK, response)
		return
	}

	// 2. Sinon, calcul dynamique du jour
	// Note: Si tu as un champ payment_method / payment_mode, décommenter la condition : AND (payment_method = 'CASH' OR payment_method IS NULL)

	db.Table(fmt.Sprintf("%s.inscriptions", schema)).
		Where("academic_year = ? AND DATE(inscription_date) = ?", academicYear, today).
		Select("COALESCE(SUM(custom_inscription_fee), 0)").Row().Scan(&response.TheoreticalInscriptions)

	db.Table(fmt.Sprintf("%s.payments", schema)).
		Where("academic_year = ? AND DATE(payment_date) = ?", academicYear, today).
		Select("COALESCE(SUM(amount_paid), 0)").Row().Scan(&response.TheoreticalMensualites)

	db.Table(fmt.Sprintf("%s.receipts", schema)).
		Where("academic_year = ? AND DATE(created_at) = ?", academicYear, today).
		Select("COALESCE(SUM(amount), 0)").Row().Scan(&response.TheoreticalOtherReceipts)

	db.Table(fmt.Sprintf("%s.expenses", schema)).
		Where("academic_year = ? AND DATE(created_at) = ?", academicYear, today).
		Select("COALESCE(SUM(amount), 0)").Row().Scan(&response.TheoreticalExpenses)

	response.TheoreticalBalance = (response.TheoreticalInscriptions + response.TheoreticalMensualites + response.TheoreticalOtherReceipts) - response.TheoreticalExpenses

	c.JSON(http.StatusOK, response)
}

// DTO pour la clôture de caisse / versement comptable
type CloseCashierDTO struct {
	DeclaredAmount float64 `json:"declared_amount" binding:"required"` // Montant réel en espèces compté dans le tiroir
	Notes          string  `json:"notes"`
}

// DTO pour le versement en banque par l'intendant
type BankDepositDTO struct {
	Amount        float64 `json:"amount" binding:"required"`
	BankName      string  `json:"bank_name" binding:"required"`      // Ex: BOA, CBAO, Ecobank
	ReferenceBank string  `json:"reference_bank" binding:"required"` // N° Bordereau de versement
}

// 1. COMPTABLE : Clôturer la caisse et transmettre le solde à l'intendant
// POST /api/v1/cash/close-session
/*
func CloseCashierSession(c *gin.Context) {
	db := middleware.GetDB(c)
	schema, exists := c.Get("school_schema")
	if !exists || schema == nil || schema == "" {
		schema = "school_espoir"
	}
	userID := c.GetUint("userID") // ID du comptable connecté

	var dto CloseCashierDTO
	if err := c.ShouldBindJSON(&dto); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Données invalides : " + err.Error()})
		return
	}

	// Insérer le transfert en attente pour l'intendant
	insertQuery := fmt.Sprintf(`
		INSERT INTO %s.cash_transfers (sender_id, transfer_type, amount, notes, status, created_at)
		VALUES (?, 'COMPTABLE_TO_INTENDANT', ?, ?, 'PENDING', NOW())
		RETURNING id
	`, schema)

	var transferID uint
	err := db.Raw(insertQuery, userID, dto.DeclaredAmount, dto.Notes).Scan(&transferID).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur lors de la clôture de caisse"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message":     "Caisse clôturée avec succès. Versement transmis à l'intendant.",
		"transfer_id": transferID,
		"amount":      dto.DeclaredAmount,
	})
}
*/
// POST /api/v1/cash/close
// POST /api/v1/cash/close-session
func CloseCashierSession(c *gin.Context) {
	db := middleware.GetDB(c)
	if db == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Connexion à la base de données indisponible."})
		return
	}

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

	// DÉBUT DE LA TRANSACTION
	//tx := db.Begin()
	if db.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Impossible d'initialiser la transaction."})
		return
	}

	// Assurer le Rollback en cas de panic inattendu
	defer func() {
		if r := recover(); r != nil {
			//tx.Rollback()
		}
	}()

	var theoretical ClosingStatusResponse

	// 1. Inscriptions (Utilisation sécurisée de GORM Scan)
	if err := db.Table(fmt.Sprintf("%s.inscriptions", schema)).
		Where("academic_year = ? AND DATE(inscription_date) = ?", input.AcademicYear, today).
		Select("COALESCE(SUM(custom_inscription_fee), 0)").
		Scan(&theoretical.TheoreticalInscriptions).Error; err != nil {
		//tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur lors du calcul des inscriptions: " + err.Error()})
		return
	}

	// 2. Paiements / Mensualités
	if err := db.Table(fmt.Sprintf("%s.payments", schema)).
		Where("academic_year = ? AND DATE(payment_date) = ?", input.AcademicYear, today).
		Select("COALESCE(SUM(amount_paid), 0)").
		Scan(&theoretical.TheoreticalMensualites).Error; err != nil {
		//tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur lors du calcul des mensualités: " + err.Error()})
		return
	}

	// 3. Autres recettes
	if err := db.Table(fmt.Sprintf("%s.receipts", schema)).
		Where("academic_year = ? AND DATE(created_at) = ?", input.AcademicYear, today).
		Select("COALESCE(SUM(amount), 0)").
		Scan(&theoretical.TheoreticalOtherReceipts).Error; err != nil {
		//tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur lors du calcul des recettes: " + err.Error()})
		return
	}

	// 4. Dépenses
	if err := db.Table(fmt.Sprintf("%s.expenses", schema)).
		Where("academic_year = ? AND DATE(created_at) = ?", input.AcademicYear, today).
		Select("COALESCE(SUM(amount), 0)").
		Scan(&theoretical.TheoreticalExpenses).Error; err != nil {
		//tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur lors du calcul des dépenses: " + err.Error()})
		return
	}

	theoreticalBalance := (theoretical.TheoreticalInscriptions + theoretical.TheoreticalMensualites + theoretical.TheoreticalOtherReceipts) - theoretical.TheoreticalExpenses
	difference := input.RealCashCounted - theoreticalBalance

	// 5. Enregistrement de la clôture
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
		"operateur":                  input.Operateur,
	}

	if err := db.Table(fmt.Sprintf("%s.cash_closings", schema)).Create(&closingData).Error; err != nil {
		//tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Impossible d'effectuer la clôture. La journée est peut-être déjà clôturée."})
		return
	}

	// 6. ENVOI DES DONNÉES VERS L'INTENDANCE (Transfert de caisse)
	if input.RealCashCounted > 0 {
		transferData := map[string]interface{}{
			"sender_id":     input.ClosedBy,
			"amount":        input.RealCashCounted,
			"transfer_type": "COMPTABLE_TO_INTENDANT",
			"status":        "PENDING",
			"notes":         fmt.Sprintf("Transfert suite clôture caisse du %s. %s", today, input.Notes),
			"created_at":    time.Now(),
		}

		if err := db.Table(fmt.Sprintf("%s.cash_transfers", schema)).Create(&transferData).Error; err != nil {
			//tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur lors de la création du transfert vers l'intendance."})
			return
		}
	}

	// Validation finale de la transaction
	if err := db.Commit().Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur lors du commit de la transaction."})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Caisse clôturée et fond de caisse transmis à l'intendance avec succès !",
		"data":    closingData,
	})
}

// 2. INTENDANT : Lister les versements en attente de validation
// GET /api/v1/cash/pending-transfers
func GetPendingTransfers(c *gin.Context) {
	db := middleware.GetDB(c)
	schema, exists := c.Get("school_schema")
	if !exists || schema == nil || schema == "" {
		schema = "school_espoir"
	}
	type PendingTransferResponse struct {
		ID         uint    `json:"id"`
		SenderID   uint    `json:"sender_id"`
		SenderName string  `json:"sender_name"`
		Amount     float64 `json:"amount"`
		Notes      string  `json:"notes"`
		CreatedAt  string  `json:"created_at"`
	}

	var results []PendingTransferResponse
	query := fmt.Sprintf(`
		SELECT 
			t.id, 
			t.sender_id, 
			COALESCE(u.full_name, u.username) AS sender_name, 
			t.amount, 
			COALESCE(t.notes, '') AS notes, 
			t.created_at
		FROM %s.cash_transfers t
		LEFT JOIN %s.users u ON u.id = t.sender_id
		WHERE t.transfer_type = 'COMPTABLE_TO_INTENDANT' AND t.status = 'PENDING'
		ORDER BY t.created_at DESC
	`, schema, schema)

	if err := db.Raw(query).Scan(&results).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Impossible de charger les transferts"})
		return
	}

	c.JSON(http.StatusOK, results)
}

// 3. INTENDANT : Valider la réception des fonds d'un comptable
// PUT /api/v1/cash/transfers/:id/validate
func ValidateTransfer(c *gin.Context) {
	db := middleware.GetDB(c)
	schema, exists := c.Get("school_schema")
	if !exists || schema == nil || schema == "" {
		schema = "school_espoir"
	}
	intendantID := c.GetUint("userID")
	transferID := c.Param("id")
	query := fmt.Sprintf(`
		UPDATE %s.cash_transfers
		SET status = 'VALIDATED', receiver_id = ?, validated_at = NOW()
		WHERE id = ? AND status = 'PENDING'
	`, schema)

	res := db.Exec(query, intendantID, transferID)
	if res.Error != nil || res.RowsAffected == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Versement introuvable ou déjà validé"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Fonds encaissés avec succès dans la caisse Intendance"})
}

// 4. INTENDANT : Enregistrer un dépôt d'espèces vers le compte bancaire de l'école
// POST /api/v1/cash/bank-deposit
func CreateBankDeposit(c *gin.Context) {
	db := middleware.GetDB(c)
	schema, exists := c.Get("school_schema")
	if !exists || schema == nil || schema == "" {
		schema = "school_espoir"
	}
	intendantID := c.GetUint("userID")

	var dto BankDepositDTO
	if err := c.ShouldBindJSON(&dto); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Données du bordereau invalides"})
		return
	}

	query := fmt.Sprintf(`
		INSERT INTO %s.cash_transfers (sender_id, transfer_type, amount, reference_bank, notes, status, created_at, validated_at)
		VALUES (?, 'INTENDANT_TO_BANQUE', ?, ?, ?, 'VALIDATED', NOW(), NOW())
	`, schema)

	notes := fmt.Sprintf("Dépôt Banque: %s", dto.BankName)
	if err := db.Exec(query, intendantID, dto.Amount, dto.ReferenceBank, notes).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur lors de l'enregistrement du bordereau bancaire"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "Bordereau de versement bancaire enregistré avec succès"})
}

// 5. VUE GLOBALE : Récapitulatif des soldes de caisse (Tableau de bord Intendant)
// GET /api/v1/cash/summary
func GetCashSummary(c *gin.Context) {
	db := middleware.GetDB(c)
	schema, exists := c.Get("school_schema")
	if !exists || schema == nil || schema == "" {
		schema = "school_espoir"
	}

	type CashSummary struct {
		PendingComptableTotal float64 `json:"pending_comptable_total"`   // Fonds chez les comptables non encore validés
		IntendanceCashTotal   float64 `json:"intendance_cash_total"`     // Liquide RÉEL en possession de l'intendant
		IntendanceExpenses    float64 `json:"intendance_expenses_total"` // Total des dépenses petite caisse (optionnel mais utile !)
		BankTotal             float64 `json:"bank_total"`                // Total déposé en banque
	}

	var summary CashSummary

	// 1. Total en attente de validation
	queryPending := fmt.Sprintf(`
		SELECT COALESCE(SUM(amount), 0) FROM %s.cash_transfers 
		WHERE transfer_type = 'COMPTABLE_TO_INTENDANT' AND status = 'PENDING'
	`, schema)
	db.Raw(queryPending).Scan(&summary.PendingComptableTotal)

	// 2. Total des dépenses effectuées par l'intendance
	queryExpenses := fmt.Sprintf(`
		SELECT COALESCE(SUM(amount), 0) FROM %s.expenses 
		WHERE source_cash = 'INTENDANCE'
	`, schema)
	db.Raw(queryExpenses).Scan(&summary.IntendanceExpenses)

	// 3. Total versé en Banque (seuls les transferts VALIDATED comptent)
	queryBank := fmt.Sprintf(`
		SELECT COALESCE(SUM(amount), 0) FROM %s.cash_transfers 
		WHERE transfer_type = 'INTENDANT_TO_BANQUE' AND status = 'VALIDATED'
	`, schema)
	db.Raw(queryBank).Scan(&summary.BankTotal)

	// 4. Solde Caisse Intendance = (Reçu Validé) - (Déposé en Banque) - (Dépenses Petite Caisse)
	var totalReceived float64
	queryReceived := fmt.Sprintf(`
		SELECT COALESCE(SUM(amount), 0) FROM %s.cash_transfers 
		WHERE transfer_type = 'COMPTABLE_TO_INTENDANT' AND status = 'VALIDATED'
	`, schema)
	db.Raw(queryReceived).Scan(&totalReceived)

	// Calcul du solde liquide réel
	summary.IntendanceCashTotal = totalReceived - (summary.BankTotal + summary.IntendanceExpenses)

	c.JSON(http.StatusOK, summary)
}

// historique des versements
// GET /api/v1/intendance/transfers
func GetIntendanceTransfers(c *gin.Context) {
	db := middleware.GetDB(c)
	schema, exists := c.Get("school_schema")
	if !exists || schema == nil || schema == "" {
		schema = "school_espoir"
	}

	// 1. Récupération des filtres de dates et de statut
	startDate := c.Query("start_date") // Date de début ("du")
	endDate := c.Query("end_date")     // Date de fin ("au")
	status := c.Query("status")

	query := db.Table(fmt.Sprintf("%s.cash_transfers", schema)).Order("created_at DESC")

	// 2. Filtrage entre les deux dates (du / au)
	if startDate != "" && endDate != "" {
		// Du startDate 00:00:00 au endDate 23:59:59
		query = query.Where("DATE(created_at) BETWEEN ? AND ?", startDate, endDate)
	} else if startDate != "" {
		query = query.Where("DATE(created_at) >= ?", startDate)
	} else if endDate != "" {
		query = query.Where("DATE(created_at) <= ?", endDate)
	}

	// 3. Filtre par statut
	if status != "" {
		query = query.Where("status = ?", status)
	}

	var transfers []map[string]interface{}
	if err := query.Find(&transfers).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur lors de la récupération des transferts."})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": transfers,
	})
}
