package controllers

import (
	"backendschool/middleware"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

type TransferDTO struct {
	TransferType  string  `json:"transfer_type" binding:"required"` // COMPTABLE_TO_INTENDANT ou INTENDANT_TO_BANQUE
	Amount        float64 `json:"amount" binding:"required"`
	ReferenceBank string  `json:"reference_bank"`
	Operateur     string  `json:"operateur"`
}

// Initier un versement du Comptable vers l'Intendant
// POST /api/v1/cash/transfer
func CreateCashTransfer(c *gin.Context) {
	db := middleware.GetDB(c)
	schema, _ := c.Get("school_schema")
	userID := c.GetUint("userID") // ID du comptable connecté

	var dto TransferDTO
	if err := c.ShouldBindJSON(&dto); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	query := fmt.Sprintf(`
		INSERT INTO %s.cash_transfers (sender_id, transfer_type, amount, reference_bank, status, created_at)
		VALUES (?, ?, ?, ?, 'PENDING', NOW())
	`, schema)

	if err := db.Exec(query, userID, dto.TransferType, dto.Amount, dto.ReferenceBank).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur lors de la création du versement"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "Versement transmis à l'intendant pour validation"})
}

// Validation par l'intendant
// PUT /api/v1/cash/transfer/:id/validate
func ValidateCashTransfer(c *gin.Context) {
	db := middleware.GetDB(c)
	schema, _ := c.Get("school_schema")
	intendantID := c.GetUint("userID")
	transferID := c.Param("id")

	query := fmt.Sprintf(`
		UPDATE %s.cash_transfers
		SET status = 'VALIDATED', receiver_id = ?, validated_at = NOW()
		WHERE id = ? AND status = 'PENDING'
	`, schema)

	if err := db.Exec(query, intendantID, transferID).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Impossible de valider le versement"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Versement validé avec succès"})
}
