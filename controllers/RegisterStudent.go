package controllers

import (
	"backendschool/middleware"
	"backendschool/model"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// Structure pour valider les données d'inscription reçues depuis Next.js
type StudentRegistrationInput struct {
	// Informations personnelles de l'élève
	FirstName    string `json:"first_name" binding:"required"`
	LastName     string `json:"last_name" binding:"required"`
	DateOfBirth  string `json:"date_of_birth" binding:"required"` // Format: "YYYY-MM-DD"
	PlaceOfBirth string `json:"place_of_birth"`
	Gender       string `json:"gender" binding:"required"` // "M" ou "F"
	Address      string `json:"address"`

	// Informations du parent / tuteur
	ParentName  string `json:"parent_name" binding:"required"`
	ParentPhone string `json:"parent_phone" binding:"required"`
	ParentEmail string `json:"parent_email"`
	// Informations relatives à la scolarité
	ClassID              uint     `json:"class_id" binding:"required"`
	AcademicYear         string   `json:"academic_year" binding:"required"` // Ex: "2026-2027"
	CustomInscriptionFee *float64 `json:"inscription_fee_paid"`             // Optionnel (Exonération/Réduction)
	CustomMonthlyFee     *float64 `json:"custom_monthly_fee"`
	Status               string   `json:"status"` // Optionnel (Bourse)
	Operateur            string   `json:"operateur"`
}

func RegisterStudent(c *gin.Context) {
	db := middleware.GetDB(c)
	var input StudentRegistrationInput
	// Récupérer le schéma dynamique depuis le contexte (comme dans la clôture)
	schema, exists := c.Get("school_schema")
	if !exists || schema == nil || schema == "" {
		schema = "school_espoir"
	}
	// 1. Validation du JSON entrant
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 2. Parser la date de naissance (Format standard YYYY-MM-DD)
	parsedBirthDate, err := time.Parse("2006-01-02", input.DateOfBirth)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Format de date de naissance invalide (attendu: YYYY-MM-DD)"})
		return
	}

	// 3. Vérifier que la classe sélectionnée existe bien dans cette école
	var class model.Class
	if err := db.First(&class, input.ClassID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "La classe spécifiée n'existe pas"})
		return
	}

	// 4. Instancier l'objet Student
	student := model.Student{
		FirstName:    input.FirstName,
		LastName:     input.LastName,
		DateOfBirth:  parsedBirthDate,
		PlaceOfBirth: input.PlaceOfBirth,
		Gender:       input.Gender,
		ParentName:   input.ParentName,
		ParentPhone:  input.ParentPhone,
		ParentEmail:  input.ParentEmail,
		Address:      input.Address,
		AcademicYear: input.AcademicYear,
		Operateur:    input.Operateur,
		Status:       "ACTIF",
	}
	// VÉRIFICATION DE LA CAISSE (BLOCAGE SI DÉJÀ CLÔTURÉE)
	// -------------------------------------------------------------
	closed, err := IsCashClosed(db, schema.(string), input.AcademicYear)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Impossible de vérifier le statut de la caisse"})
		return
	}
	if closed {
		c.JSON(http.StatusForbidden, gin.H{
			"error": "La caisse de cette journée est déjà clôturée. Impossible d'effectuer un versement ou une inscription pour le moment.",
		})
		return
	}

	// 5. Créer l'élève en base de données
	if err := db.Table("students").Create(&student).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur lors de la création du profil de l'élève"})
		return
	}

	// 6. Créer l'inscription liée à cet élève pour l'année en cours
	inscription := model.Inscription{
		StudentID:            student.ID,
		ClassID:              class.ID,
		AcademicYear:         input.AcademicYear,
		InscriptionDate:      time.Now(),
		Status:               "ACTIVE",
		CustomInscriptionFee: input.CustomInscriptionFee,
		CustomMonthlyFee:     input.CustomMonthlyFee,
	}

	if err := db.Table("inscriptions").Create(&inscription).Error; err != nil {
		// Grâce à la contrainte unique_student_year en BD, PostgreSQL bloquera
		// automatiquement si l'élève est déjà inscrit pour cette même année académique.
		c.JSON(http.StatusInternalServerError, gin.H{"error": "L'élève est déjà inscrit pour cette année académique ou une erreur est survenue"})
		return
	}

	// 7. Retourner une réponse claire au front Next.js
	c.JSON(http.StatusCreated, gin.H{
		"message":        "Élève enregistré et inscrit avec succès",
		"student_id":     student.ID,
		"inscription_id": inscription.ID,
		"class_name":     class.Name,
		"academic_year":  inscription.AcademicYear,
	})
}
