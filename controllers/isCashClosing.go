package controllers

import (
	"fmt"
	"time"

	"gorm.io/gorm"
)

// IsCashClosed vérifie si la caisse du jour est déjà clôturée pour l'année académique donnée
func IsCashClosed(db *gorm.DB, schema string, academicYear string) (bool, error) {
	today := time.Now().Format("2006-01-02")
	var count int64

	err := db.Table(fmt.Sprintf("%s.cash_closings", schema)).
		Where("academic_year = ? AND closing_date = ?", academicYear, today).
		Count(&count).Error

	if err != nil {
		return false, err
	}

	return count > 0, nil
}
