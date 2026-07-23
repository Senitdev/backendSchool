package model

import "time"

// Subject représente une matière globale dans le catalogue
type Subject struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Code      string    `gorm:"unique;not null" json:"code"` // Ex: "MATH", "SVT"
	Name      string    `gorm:"not null" json:"name"`        // Ex: "Mathématiques"
	Category  string    `json:"category"`                    // Ex: "SCIENTIFIQUE", "LITTERAIRE"
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ClassSubject représente l'association d'une matière à une classe pour une année scolaire
type ClassSubject struct {
	ID           uint   `gorm:"primaryKey" json:"id"`
	ClassID      uint   `gorm:"not null" json:"class_id"`
	SubjectID    uint   `gorm:"not null" json:"subject_id"`
	TeacherID    *uint  `json:"teacher_id"` // Pointeur pour gérer la valeur NULL si aucun prof n'est encore affecté
	Coefficient  int    `gorm:"default:1" json:"coefficient"`
	AcademicYear string `gorm:"not null" json:"academic_year"` // Ex: "2026-2027"

	// Associations pour faciliter la lecture des données (preload/joins)
	Subject *Subject `gorm:"foreignKey:SubjectID" json:"subject,omitempty"`
	// Teacher *Teacher `gorm:"foreignKey:TeacherID" json:"teacher,omitempty"` // Décommente si ta struct Teacher est accessible ici
}

// ClassSubjectResponse est une structure pratique pour renvoyer les données formatées au frontend
type ClassSubjectResponse struct {
	ID           uint   `json:"id"`
	ClassID      uint   `json:"class_id"`
	SubjectID    uint   `json:"subject_id"`
	SubjectName  string `json:"subject_name"`
	SubjectCode  string `json:"subject_code"`
	Category     string `json:"subject_category"`
	Coefficient  int    `json:"coefficient"`
	TeacherID    *uint  `json:"teacher_id"`
	TeacherName  string `json:"teacher_name"` // Ex: "M. Touré" ou "Non assigné"
	AcademicYear string `json:"academic_year"`
}
