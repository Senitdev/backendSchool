package controllers

import (
	"fmt"

	"gorm.io/gorm"
)

// GetIntendanceCashBalance calcule le solde actuel disponible dans la caisse de l'Intendant
func GetIntendanceCashBalance(db *gorm.DB, schema string) (float64, error) {

	if schema == "" {
		schema = "school_espoir"
	}

	// 1. Somme des réceptions venant de la comptabilité (Entrées)
	var totalReceived float64
	queryIn := fmt.Sprintf(`
		SELECT COALESCE(SUM(amount), 0) 
		FROM %s.cash_transfers 
		WHERE transfer_type = 'COMPTABLE_TO_INTENDANT' 
		  AND status = 'VALIDATED'
	`, schema)

	if err := db.Raw(queryIn).Scan(&totalReceived).Error; err != nil {
		return 0, err
	}
	fmt.Println("schema base de donnees :", totalReceived)
	// 2. Somme des versements faits vers la banque par l'intendant (Sorties 1)
	var totalBankDeposits float64
	queryBank := fmt.Sprintf(`
		SELECT COALESCE(SUM(amount), 0) 
		FROM %s.cash_transfers 
		WHERE transfer_type = 'INTENDANT_TO_BANQUE' 
		  AND status = 'VALIDATED'
	`, schema)

	if err := db.Raw(queryBank).Scan(&totalBankDeposits).Error; err != nil {
		return 0, err
	}

	// 3. Somme des dépenses de petite caisse effectuées par l'intendant (Sorties 2)
	var totalExpenses float64
	queryExpenses := fmt.Sprintf(`
		SELECT COALESCE(SUM(amount), 0) 
		FROM %s.expenses 
		WHERE source_cash = 'INTENDANCE'
	`, schema)

	if err := db.Raw(queryExpenses).Scan(&totalExpenses).Error; err != nil {
		return 0, err
	}

	// Solde = Entrées - Sorties
	balance := totalReceived - (totalBankDeposits + totalExpenses)
	return balance, nil
}
