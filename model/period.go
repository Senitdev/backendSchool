package model

import "time"

type Period struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	Libelle      string    `gorm:"type:varchar(100);not null" json:"libelle"`     // Ex: "Semestre 1"
	AcademicYear string    `gorm:"type:varchar(9);not null" json:"academic_year"` // Ex: "2025-2026"
	StartDate    time.Time `json:"start_date"`
	EndDate      time.Time `json:"end_date"`
	IsLocked     bool      `gorm:"default:false" json:"is_locked"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}
