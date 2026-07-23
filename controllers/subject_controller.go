package controllers

import (
	"backendschool/middleware"
	"backendschool/model"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

// ==========================================
// I. ENDPOINTS DU CATALOGUE GLOBAL (SUBJECTS)
// ==========================================

// CreateSubject - POST /api/subjects
func CreateSubject(c *gin.Context) {
	db := middleware.GetDB(c)
	schema, _ := c.Get("school_schema")
	if schema == nil || schema == "" {
		schema = "school_espoir"
	}

	var input struct {
		Code     string `json:"code" binding:"required"`
		Name     string `json:"name" binding:"required"`
		Category string `json:"category"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	tableName := fmt.Sprintf("%s.subjects", schema)

	// 1. Vérifier manuellement si le code existe déjà pour renvoyer un message clair
	var count int64
	db.Table(tableName).Where("code = ?", input.Code).Count(&count)
	if count > 0 {
		c.JSON(http.StatusConflict, gin.H{
			"error": fmt.Sprintf("Le code matière '%s' est déjà utilisé par une autre discipline.", input.Code),
		})
		return
	}

	// 2. Préparer l'objet
	subject := model.Subject{
		Code:     input.Code,
		Name:     input.Name,
		Category: input.Category,
	}

	// 3. Insertion
	if err := db.Table(tableName).Create(&subject).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur lors de la création de la matière."})
		return
	}

	c.JSON(http.StatusCreated, subject)
}

// GetSubjects - GET /api/subjects
func GetSubjects(c *gin.Context) {
	db := middleware.GetDB(c)
	schema, _ := c.Get("school_schema")
	if schema == nil || schema == "" {
		schema = "school_espoir"
	}

	var subjects []model.Subject
	if err := db.Table(fmt.Sprintf("%s.subjects", schema)).Find(&subjects).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur lors de la récupération des matières"})
		return
	}

	c.JSON(http.StatusOK, subjects)
}

// ==========================================
// II. ENDPOINTS DES PROGRAMMES DE CLASSES (CLASS_SUBJECTS)
// ==========================================

// AssignSubjectToClass - POST /api/classes/:class_id/subjects
func AssignSubjectToClass(c *gin.Context) {
	db := middleware.GetDB(c)
	schema, _ := c.Get("school_schema")
	if schema == nil || schema == "" {
		schema = "school_espoir"
	}

	classID := c.Param("class_id")

	var input struct {
		SubjectID    uint   `json:"subject_id" binding:"required"`
		TeacherID    *uint  `json:"teacher_id"`
		Coefficient  int    `json:"coefficient" binding:"required,min=1"`
		AcademicYear string `json:"academic_year" binding:"required"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Conversion propre de l'ID de la classe
	var classExists int64
	db.Table(fmt.Sprintf("%s.classes", schema)).Where("id = ?", classID).Count(&classExists)
	if classExists == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Classe non trouvée"})
		return
	}

	// Création du lien
	var classIDUint uint
	fmt.Sscanf(classID, "%d", &classIDUint)

	classSubject := model.ClassSubject{
		ClassID:      classIDUint,
		SubjectID:    input.SubjectID,
		TeacherID:    input.TeacherID,
		Coefficient:  input.Coefficient,
		AcademicYear: input.AcademicYear,
	}

	// Enregistrement
	tableName := fmt.Sprintf("%s.class_subjects", schema)
	if err := db.Table(tableName).Create(&classSubject).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Cette matière est déjà associée à cette classe pour cette année scolaire"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "Matière ajoutée au programme avec succès !", "data": classSubject})
}

// GetClassProgram - GET /api/classes/:class_id/subjects
// Récupère toutes les matières d'une classe avec les détails du prof et de la matière (Jointure SQL brute pour être 100% sûr des schémas)
func GetClassProgram(c *gin.Context) {
	db := middleware.GetDB(c)
	schema, _ := c.Get("school_schema")
	if schema == nil || schema == "" {
		schema = "school_espoir"
	}

	classID := c.Param("class_id")
	academicYear := c.Query("academic_year") // On passe l'année académique en paramètre de requête (ex: ?academic_year=2026-2027)

	if academicYear == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Le paramètre academic_year est obligatoire"})
		return
	}

	var program []model.ClassSubjectResponse

	// Requête SQL robuste avec jointures pour récupérer le nom de la matière et de l'enseignant
	query := fmt.Sprintf(`
		SELECT 
			cs.id, 
			cs.class_id, 
			cs.subject_id, 
			s.name AS subject_name, 
			s.code AS subject_code, 
			s.category AS subject_category,
			cs.coefficient, 
			cs.teacher_id, 
			COALESCE(t.first_name || ' ' || t.last_name, 'Non assigné') AS teacher_name,
			cs.academic_year
		FROM %[1]s.class_subjects cs
		JOIN %[1]s.subjects s ON cs.subject_id = s.id
		LEFT JOIN %[1]s.teachers t ON cs.teacher_id = t.id
		WHERE cs.class_id = ? AND cs.academic_year = ?
		ORDER BY s.name ASC
	`, schema)

	if err := db.Raw(query, classID, academicYear).Scan(&program).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur lors du chargement du programme de la classe"})
		return
	}

	c.JSON(http.StatusOK, program)
}

// UpdateClassSubject - PUT /api/classes/:class_id/subjects/:id

// UpdateSubject - PUT /api/v1/config/subjects/:id
func UpdateSubject(c *gin.Context) {
	db := middleware.GetDB(c)
	schema, _ := c.Get("school_schema")
	if schema == nil || schema == "" {
		schema = "school_espoir"
	}

	subjectID := c.Param("id")

	var input struct {
		Code     string `json:"code" binding:"required"`
		Name     string `json:"name" binding:"required"`
		Category string `json:"category"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 1. Vérifier si des notes ont déjà été saisies pour cette matière
	var countGrades int64
	queryGrades := fmt.Sprintf(`
		SELECT COUNT(*) FROM %[1]s.grades g
		JOIN %[1]s.evaluations e ON g.evaluation_id = e.id
		WHERE e.subject_id = ?
	`, schema)

	if err := db.Raw(queryGrades, subjectID).Scan(&countGrades).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur lors de la vérification des notes."})
		return
	}

	if countGrades > 0 {
		c.JSON(http.StatusForbidden, gin.H{
			"error": "Impossible de modifier cette matière car des notes y sont déjà rattachées.",
		})
		return
	}

	// 2. Mettre à jour la matière
	tableName := fmt.Sprintf("%s.subjects", schema)
	updates := map[string]interface{}{
		"code":     input.Code,
		"name":     input.Name,
		"category": input.Category,
	}

	if err := db.Table(tableName).Where("id = ?", subjectID).Updates(updates).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Impossible de mettre à jour la matière."})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Matière mise à jour avec succès !"})
}

// DeleteSubject - DELETE /api/v1/config/subjects/:id
func DeleteSubject(c *gin.Context) {
	db := middleware.GetDB(c)
	schema, _ := c.Get("school_schema")
	if schema == nil || schema == "" {
		schema = "school_espoir"
	}

	subjectID := c.Param("id")

	// 1. Vérifier si des notes existent pour cette matière
	var countGrades int64
	queryGrades := fmt.Sprintf(`
		SELECT COUNT(*) FROM %[1]s.grades g
		JOIN %[1]s.evaluations e ON g.evaluation_id = e.id
		WHERE e.subject_id = ?
	`, schema)

	if err := db.Raw(queryGrades, subjectID).Scan(&countGrades).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur lors de la vérification des notes."})
		return
	}

	if countGrades > 0 {
		c.JSON(http.StatusForbidden, gin.H{
			"error": "Suppression impossible : des notes ont déjà été saisies pour cette matière.",
		})
		return
	}

	// 2. Supprimer la matière
	tableName := fmt.Sprintf("%s.subjects", schema)
	if err := db.Table(tableName).Where("id = ?", subjectID).Delete(&model.Subject{}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Impossible de supprimer la matière."})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Matière supprimée avec succès !"})
}
