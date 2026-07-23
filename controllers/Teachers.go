package controllers

import (
	"backendschool/middleware"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type Teacher struct {
	ID          int     `json:"id"`
	FirstName   string  `json:"first_name"`
	LastName    string  `json:"last_name"`
	Phone       string  `json:"phone"`
	Subject     string  `json:"subject"`
	PaymentType string  `json:"payment_type"` // 'MONTHLY_FIXED' ou 'HOURLY'
	BaseRate    float64 `json:"base_rate"`
}

type HourInput struct {
	TeacherID    int     `json:"teacher_id" binding:"required"`
	AcademicYear string  `json:"academic_year" binding:"required"`
	ClassName    string  `json:"class_name" binding:"required"`
	DateChecked  string  `json:"date_checked" binding:"required"` // Format YYYY-MM-DD
	HoursCount   float64 `json:"hours_count" binding:"required"`
	Notes        string  `json:"notes"`
}

type PaymentInputs struct {
	TeacherID       int       `json:"teacher_id" binding:"required"`
	AcademicYear    string    `json:"academic_year" binding:"required"`
	PeriodMonth     int       `json:"period_month" binding:"required"`
	PeriodYear      int       `json:"period_year" binding:"required"`
	BonusAmount     float64   `json:"bonus_amount"`
	DeductionAmount float64   `json:"deduction_amount"`
	PaymentMethod   string    `json:"payment_method" binding:"required"`
	ReferenceNumber string    `json:"reference_number"`
	PaidBy          string    `json:"paid_by" binding:"required"`
	PaidAt          time.Time `gorm:"column:paid_at" json:"paid_at"`
}

// add teacher
// POST /api/v1/teachers
func CreateTeacher(c *gin.Context) {
	db := middleware.GetDB(c)
	schema, _ := c.Get("school_schema")
	if schema == nil || schema == "" {
		schema = "school_espoir"
	}

	var input struct {
		FirstName   string  `json:"first_name" binding:"required"`
		LastName    string  `json:"last_name" binding:"required"`
		Phone       string  `json:"phone" binding:"required"`
		Subject     string  `json:"subject"`
		PaymentType string  `json:"payment_type" binding:"required"` // 'MONTHLY_FIXED' ou 'HOURLY'
		BaseRate    float64 `json:"base_rate" binding:"required"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Données invalides"})
		return
	}

	err := db.Table(fmt.Sprintf("%s.teachers", schema)).Create(&input).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Impossible de créer l'enseignant"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Enseignant créé avec succès !"})
}

// 1. GET /api/v1/teachers
func GetTeachers(c *gin.Context) {
	db := middleware.GetDB(c)
	schema, _ := c.Get("school_schema")
	if schema == nil || schema == "" {
		schema = "school_espoir"
	}

	var teachers []Teacher
	err := db.Table(fmt.Sprintf("%s.teachers", schema)).
		Where("status = 'ACTIVE'").
		Order("last_name ASC").
		Scan(&teachers).Error

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, teachers)
}

// 2. POST /api/v1/teachers/hours
func AddTeacherHours(c *gin.Context) {
	db := middleware.GetDB(c)
	schema, _ := c.Get("school_schema")
	if schema == nil || schema == "" {
		schema = "school_espoir"
	}

	var input HourInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err := db.Table(fmt.Sprintf("%s.teacher_hours", schema)).Create(&input).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Impossible d'enregistrer les heures"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Émargement enregistré avec succès !"})
}

// 3. GET /api/v1/teachers/preview-payroll?teacher_id=1&month=10&year=2026&academic_year=2026-2027
func PreviewPayroll(c *gin.Context) {
	db := middleware.GetDB(c)
	schema, _ := c.Get("school_schema")
	if schema == nil || schema == "" {
		schema = "school_espoir"
	}

	teacherID := c.Query("teacher_id")
	monthStr := c.Query("month")
	yearStr := c.Query("year")
	academicYear := c.Query("academic_year")

	var teacher Teacher
	if err := db.Table(fmt.Sprintf("%s.teachers", schema)).Where("id = ?", teacherID).First(&teacher).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Enseignant introuvable"})
		return
	}

	var hoursWorked float64 = 0
	var baseAmount float64 = 0

	if teacher.PaymentType == "HOURLY" {
		// Sommer les heures de l'enseignant pour le mois civil concerné
		startDate := fmt.Sprintf("%s-%02s-01", yearStr, monthStr)
		// On prend une date de fin large pour englober tout le mois
		endDate := fmt.Sprintf("%s-%02s-31", yearStr, monthStr)

		db.Table(fmt.Sprintf("%s.teacher_hours", schema)).
			Where("teacher_id = ? AND academic_year = ? AND date_checked BETWEEN ? AND ?", teacherID, academicYear, startDate, endDate).
			Select("COALESCE(SUM(hours_count), 0)").Row().Scan(&hoursWorked)

		baseAmount = hoursWorked * teacher.BaseRate
	} else {
		baseAmount = teacher.BaseRate
	}

	c.JSON(http.StatusOK, gin.H{
		"teacher":      teacher,
		"hours_worked": hoursWorked,
		"base_amount":  baseAmount,
		"period_month": monthStr,
		"period_year":  yearStr,
	})
}

// 4. POST /api/v1/teachers/pay
// Structure représentant la table school_espoir.teacher_payments
type TeacherPayment struct {
	ID              int       `gorm:"primaryKey;autoIncrement" json:"id"`
	TeacherID       int       `gorm:"column:teacher_id" json:"teacher_id"`
	AcademicYear    string    `gorm:"column:academic_year" json:"academic_year"`
	PeriodMonth     int       `gorm:"column:period_month" json:"period_month"`
	PeriodYear      int       `gorm:"column:period_year" json:"period_year"`
	HoursWorked     float64   `gorm:"column:hours_worked" json:"hours_worked"`
	BaseAmount      float64   `gorm:"column:base_amount" json:"base_amount"`
	BonusAmount     float64   `gorm:"column:bonus_amount" json:"bonus_amount"`
	DeductionAmount float64   `gorm:"column:deduction_amount" json:"deduction_amount"`
	NetPaid         float64   `gorm:"column:net_paid" json:"net_paid"`
	PaymentMethod   string    `gorm:"column:payment_method" json:"payment_method"`
	ReferenceNumber string    `gorm:"column:reference_number" json:"reference_number"`
	PaidBy          string    `gorm:"column:paid_by" json:"paid_by"`
	PaidAt          time.Time `gorm:"column:paid_at" json:"paid_at"`
}

// Structure représentant la table school_espoir.expenses

// 2. Modifie la création de la dépense dans ta fonction ProcessSalaryPayment :
func ProcessSalaryPayment(c *gin.Context) {
	db := middleware.GetDB(c)
	schema, _ := c.Get("school_schema")
	if schema == nil || schema == "" {
		schema = "school_espoir"
	}

	var input PaymentInputs
	if err := c.ShouldBindJSON(&input); err != nil {
		fmt.Println("❌ ERREUR BINDING JSON :", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Récupérer les informations de l'enseignant
	var teacher Teacher
	if err := db.Table(fmt.Sprintf("%s.teachers", schema)).Where("id = ?", input.TeacherID).First(&teacher).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Enseignant non trouvé"})
		return
	}

	// Vérifier si déjà payé pour ce mois
	var count int64
	db.Table(fmt.Sprintf("%s.teacher_payments", schema)).
		Where("teacher_id = ? AND period_month = ? AND period_year = ? AND academic_year = ?", input.TeacherID, input.PeriodMonth, input.PeriodYear, input.AcademicYear).
		Count(&count)

	if count > 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Le salaire de cet enseignant pour ce mois a déjà été payé."})
		return
	}

	// Calculer la base
	var hoursWorked float64 = 0
	var baseAmount float64 = 0

	if teacher.PaymentType == "HOURLY" {
		startDate := fmt.Sprintf("%d-%02d-01", input.PeriodYear, input.PeriodMonth)
		endDate := fmt.Sprintf("%d-%02d-31", input.PeriodYear, input.PeriodMonth)
		db.Table(fmt.Sprintf("%s.teacher_hours", schema)).
			Where("teacher_id = ? AND academic_year = ? AND date_checked BETWEEN ? AND ?", input.TeacherID, input.AcademicYear, startDate, endDate).
			Select("COALESCE(SUM(hours_count), 0)").Row().Scan(&hoursWorked)
		baseAmount = hoursWorked * teacher.BaseRate
	} else {
		baseAmount = teacher.BaseRate
	}

	netPaid := baseAmount + input.BonusAmount - input.DeductionAmount
	fmt.Println("Net paiement : ", netPaid)
	// Début de la transaction
	/*tx := db.Begin()
	if tx.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur lors du démarrage de la transaction"})
		return
	}*/
	// 1. Enregistrer le paiement
	payment := TeacherPayment{
		TeacherID:       input.TeacherID,
		AcademicYear:    input.AcademicYear,
		PeriodMonth:     input.PeriodMonth,
		PeriodYear:      input.PeriodYear,
		HoursWorked:     hoursWorked,
		BaseAmount:      baseAmount,
		BonusAmount:     input.BonusAmount,
		DeductionAmount: input.DeductionAmount,
		NetPaid:         netPaid,
		PaymentMethod:   input.PaymentMethod,
		ReferenceNumber: input.ReferenceNumber,
		PaidBy:          input.PaidBy,
		PaidAt:          time.Now(), // Utilisation de time.Time
	}

	if err := db.Table(fmt.Sprintf("%s.teacher_payments", schema)).Create(&payment).Error; err != nil {
		fmt.Println("❌ ERREUR DB CRÉATION PAIEMENT :", err)
		//tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur d'écriture de paie"})
		return
	}

	// 2. Générer automatiquement la dépense associée en respectant TA structure

	expense := Expense{
		AcademicYear: input.AcademicYear,
		Category:     "PERSONNEL", // Catégorie RH/Personnel
		Title:        fmt.Sprintf("Salaire %02d/%d", input.PeriodMonth, input.PeriodYear),
		Amount:       netPaid,
		Beneficiary:  fmt.Sprintf("%s %s", teacher.FirstName, teacher.LastName),
		Description:  fmt.Sprintf("Paiement de salaire pour l'enseignant %s %s (%s)", teacher.FirstName, teacher.LastName, teacher.Subject),
		CreatedBy:    "test",
	}

	if err := db.Table(fmt.Sprintf("%s.expenses", schema)).Create(&expense).Error; err != nil {
		//	tx.Rollback()
		fmt.Println("❌ ERREUR DB CRÉATION DÉPENSE (EXPENSE) :", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur d'écriture dans le journal des dépenses"})
		return
	}

	//tx.Commit()

	c.JSON(http.StatusOK, gin.H{
		"message": "Fiche de paie enregistrée et caisse mise à jour !",
		"data":    payment,
	})
}
