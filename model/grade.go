package model

import "time"

// Evaluation représente un devoir, un contrôle ou un examen planifié
type Evaluation struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	ClassID      uint      `gorm:"not null" json:"class_id"`
	SubjectID    uint      `gorm:"not null" json:"subject_id"`
	TeacherID    *uint     `json:"teacher_id"`
	Title        string    `gorm:"not null" json:"title"`          // Ex: "Devoir de Contrôle 1"
	Type         string    `gorm:"not null" json:"type"`           // "DEVOIR" ou "EXAMEN"
	MaxScore     float64   `gorm:"default:20.0" json:"max_score"`  // Note max (ex: 20)
	IsLocked     bool      `gorm:"default:false" json:"is_locked"` // Si l'évaluation est verrouillée pour la saisie
	Period       string    `gorm:"not null" json:"period"`         // "SEMESTRE_1", "SEMESTRE_2"
	AcademicYear string    `gorm:"not null" json:"academic_year"`  // "2026-2027"
	DateEval     time.Time `gorm:"type:date;default:CURRENT_DATE" json:"date_eval"`
	CreatedAt    time.Time `json:"created_at"`
}

// Grade représente la note attribuée à un élève pour une évaluation spécifique
type Grade struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	EvaluationID uint      `gorm:"not null" json:"evaluation_id"`
	StudentID    uint      `gorm:"not null" json:"student_id"`
	Score        *float64  `json:"score"` // Pointeur pour pouvoir stocker du NULL si l'élève était absent
	IsAbsent     bool      `gorm:"default:false" json:"is_absent"`
	Comment      string    `json:"comment"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// StudentGradeInput est une structure d'aide pour recevoir la note d'un élève depuis le frontend
type StudentGradeInput struct {
	StudentID uint     `json:"student_id" binding:"required"`
	Score     *float64 `json:"score"` // Permet de gérer la saisie vide ou l'absence
	IsAbsent  bool     `json:"is_absent"`
	Comment   string   `json:"comment"`
}

// BatchGradesInput est la structure reçue quand le prof valide tout le carnet de notes d'une évaluation
type BatchGradesInput struct {
	ID           uint                `json:"id"` // ID de l'évaluation
	ClassID      uint                `json:"class_id" binding:"required"`
	SubjectID    uint                `json:"subject_id" binding:"required"`
	TeacherID    *uint               `json:"teacher_id"`
	Title        string              `json:"title" binding:"required"` // Ex: "Devoir 1"
	Type         string              `json:"type" binding:"required"`  // "DEVOIR" ou "EXAMEN"
	Period       string              `json:"period" binding:"required"`
	AcademicYear string              `json:"academic_year" binding:"required"`
	DateEval     string              `json:"date_eval" binding:"required"` // Format: "YYYY-MM-DD"
	Grades       []StudentGradeInput `json:"grades" binding:"required"`
}
