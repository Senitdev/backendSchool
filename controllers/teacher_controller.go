package controllers

import (
	"backendschool/middleware"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

// --- DTOs pour le Cahier de Texte ---
type SaveTextbookInput struct {
	CourseID        string   `json:"course_id" binding:"required"`
	Title           string   `json:"title" binding:"required"`
	Content         string   `json:"content" binding:"required"`
	HomeworkContent string   `json:"homework_content"`
	HomeworkDueDate *string  `json:"homework_due_date"` // Format "YYYY-MM-DD" optionnel
	AttachmentURLs  []string `json:"attachment_urls"`
}

// --- DTOs pour la Gestion des Appels ---
type AttendanceItemInput struct {
	StudentID string `json:"student_id" binding:"required"`
	Status    string `json:"status" binding:"required"` // 'PRESENT', 'ABSENT', 'LATE', 'EXCUSED'
	Comment   string `json:"comment"`
}

type SubmitAttendanceInput struct {
	CourseID string                `json:"course_id" binding:"required"`
	Records  []AttendanceItemInput `json:"records" binding:"required"`
}

// ==========================================
// 1. CAHIER DE TEXTE (Create / Update)
// ==========================================
// POST /api/v1/teacher/textbook
func SaveTextbookEntry(c *gin.Context) {
	db := middleware.GetDB(c)
	var input SaveTextbookInput

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Récupération du schéma multi-tenant
	schema, exists := c.Get("school_schema")
	if !exists {
		schema = "school_espoir" // Fallback par défaut
	}

	targetTable := fmt.Sprintf("%s.textbook_entries", schema)

	// Formatage optionnel de la date de devoir
	var dueDate *time.Time
	if input.HomeworkDueDate != nil && *input.HomeworkDueDate != "" {
		parsedDate, err := time.Parse("2006-01-02", *input.HomeworkDueDate)
		if err == nil {
			dueDate = &parsedDate
		}
	}

	// Upsert dans le schéma dynamique
	query := fmt.Sprintf(`
		INSERT INTO %s (course_id, title, content, homework_content, homework_due_date, attachment_urls, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, NOW())
		ON CONFLICT (course_id)
		DO UPDATE SET 
			title = EXCLUDED.title,
			content = EXCLUDED.content,
			homework_content = EXCLUDED.homework_content,
			homework_due_date = EXCLUDED.homework_due_date,
			attachment_urls = EXCLUDED.attachment_urls,
			updated_at = NOW()
	`, targetTable)

	err := db.Exec(query,
		input.CourseID,
		input.Title,
		input.Content,
		input.HomeworkContent,
		dueDate,
		input.AttachmentURLs,
	).Error

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Erreur lors de l'enregistrement du cahier de texte: %s", err.Error())})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":   "Cahier de texte mis à jour avec succès",
		"course_id": input.CourseID,
	})
}

// GET /api/v1/teacher/textbook/:course_id
func GetTextbookEntry(c *gin.Context) {
	db := middleware.GetDB(c)
	courseID := c.Param("course_id")

	schema, exists := c.Get("school_schema")
	if !exists {
		schema = "school_espoir"
	}

	var entry struct {
		ID              string     `json:"id"`
		CourseID        string     `json:"course_id"`
		Title           string     `json:"title"`
		Content         string     `json:"content"`
		HomeworkContent string     `json:"homework_content"`
		HomeworkDueDate *time.Time `json:"homework_due_date"`
		AttachmentURLs  []string   `json:"attachment_urls" gorm:"type:text[]"`
		CreatedAt       time.Time  `json:"created_at"`
		UpdatedAt       time.Time  `json:"updated_at"`
	}

	query := fmt.Sprintf("SELECT * FROM %s.textbook_entries WHERE course_id = ?", schema)
	if err := db.Raw(query, courseID).Scan(&entry).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Impossible de charger le cahier de texte"})
		return
	}

	c.JSON(http.StatusOK, entry)
}

// ==========================================
// 2. GESTION DES PRÉSENCES / APPEL
// ==========================================
// POST /api/v1/teacher/attendance
func SubmitAttendance(c *gin.Context) {
	db := middleware.GetDB(c)
	var input SubmitAttendanceInput

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	schema, exists := c.Get("school_schema")
	if !exists {
		schema = "school_espoir"
	}

	// Récupérer l'ID de l'enseignant connecté depuis le JWT / Context
	recordedBy := c.GetString("user_id")
	if recordedBy == "" {
		recordedBy = c.GetString("userEmail") // Selon ton middleware auth
	}

	targetTable := fmt.Sprintf("%s.attendances", schema)

	// Transaction pour garantir l'enregistrement atomique de la classe
	//tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			//		tx.Rollback()
		}
	}()

	upsertQuery := fmt.Sprintf(`
		INSERT INTO %s (course_id, student_id, status, comment, recorded_by)
		VALUES (?, ?, ?, ?, ?)
		ON CONFLICT (course_id, student_id)
		DO UPDATE SET 
			status = EXCLUDED.status,
			comment = EXCLUDED.comment,
			recorded_by = EXCLUDED.recorded_by,
			created_at = NOW()
	`, targetTable)

	for _, rec := range input.Records {
		if err := db.Exec(upsertQuery, input.CourseID, rec.StudentID, rec.Status, rec.Comment, recordedBy).Error; err != nil {
			db.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Erreur lors de l'enregistrement de l'élève %s: %s", rec.StudentID, err.Error())})
			return
		}
	}

	if err := db.Commit().Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur lors de la validation de la transaction"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":        "Appel enregistré avec succès",
		"total_students": len(input.Records),
	})
}

// GET /api/v1/teacher/attendance/:course_id
func GetCourseAttendance(c *gin.Context) {
	db := middleware.GetDB(c)
	courseID := c.Param("course_id")

	schema, exists := c.Get("school_schema")
	if !exists {
		schema = "school_espoir"
	}

	type AttendanceRecord struct {
		ID        string    `json:"id"`
		StudentID string    `json:"student_id"`
		Status    string    `json:"status"`
		Comment   string    `json:"comment"`
		CreatedAt time.Time `json:"created_at"`
	}

	var records []AttendanceRecord
	query := fmt.Sprintf("SELECT id, student_id, status, comment, created_at FROM %s.attendances WHERE course_id = ?", schema)

	if err := db.Raw(query, courseID).Scan(&records).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur lors de la récupération des présences"})
		return
	}

	c.JSON(http.StatusOK, records)
}

// --- Structure pour le planning d'un enseignant ---
type TeacherScheduleItem struct {
	CourseID    string    `json:"course_id"`
	ClassID     string    `json:"class_id"`
	ClassName   string    `json:"class_name"`
	SubjectID   string    `json:"subject_id"`
	SubjectName string    `json:"subject_name"`
	StartTime   time.Time `json:"start_time"`
	EndTime     time.Time `json:"end_time"`
	RoomName    string    `json:"room_name"`
	ID          string    `json:"id"`
}

// GET /api/v1/teacher/schedule?date=2026-07-29
// GET /api/v1/teacher/schedule?teacher_id=1
func GetTeacherSchedule(c *gin.Context) {
	db := middleware.GetDB(c)

	schema, exists := c.Get("school_schema")
	if !exists {
		schema = "school_espoir"
	}

	// 1. Récupération du teacher_id depuis la query ou le JWT
	teacherIDStr := c.Query("teacher_id")
	if teacherIDStr == "" {
		teacherIDStr = c.GetString("user_id")
		if teacherIDStr == "" {
			teacherIDStr = c.GetString("sub")
		}
	}

	// 2. Conversion explicite de la chaîne en INTEGER pour PostgreSQL
	teacherID, err := strconv.Atoi(teacherIDStr)
	if err != nil || teacherID <= 0 {
		// Si l'ID n'est pas un entier valide ou est absent, on retourne un tableau vide
		c.JSON(http.StatusOK, []TeacherScheduleItem{})
		return
	}

	dateParam := c.Query("date")
	var query string
	var args []interface{}

	if dateParam != "" {
		query = fmt.Sprintf(`
			SELECT 
				co.id as id,
				co.class_id,
				cl.name as class_name,
				co.subject_id,
				su.name as subject_name,
				co.teacher_id,
				CONCAT(t.first_name, ' ', t.last_name) as teacher_name,
				co.room_name,
				co.start_time,
				co.end_time
			FROM %s.courses co
			JOIN %s.classes cl ON co.class_id = cl.id
			JOIN %s.subjects su ON co.subject_id = su.id
			LEFT JOIN %s.teachers t ON co.teacher_id = t.id
			WHERE co.teacher_id = ? AND DATE(co.start_time) = ?
			ORDER BY co.start_time ASC
		`, schema, schema, schema, schema)
		args = append(args, teacherID, dateParam)
	} else {
		query = fmt.Sprintf(`
			SELECT 
				co.id as id,
				co.class_id,
				cl.name as class_name,
				co.subject_id,
				su.name as subject_name,
				co.teacher_id,
				CONCAT(t.first_name, ' ', t.last_name) as teacher_name, -- 👈 Changé 'u.' en 't.'
				co.room_name,
				co.start_time,
				co.end_time
			FROM %s.courses co
			JOIN %s.classes cl ON co.class_id = cl.id
			JOIN %s.subjects su ON co.subject_id = su.id
			LEFT JOIN %s.teachers t ON co.teacher_id = t.id
			WHERE co.teacher_id = ?
			ORDER BY co.start_time ASC
		`, schema, schema, schema, schema)
		args = append(args, teacherID)
	}
	var schedule []TeacherScheduleItem
	if err := db.Raw(query, args...).Scan(&schedule).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Erreur lors de la récupération du planning: %s", err.Error())})
		return
	}

	c.JSON(http.StatusOK, schedule)
}

// GET /api/v1/teacher/classes/:class_id/students
// Récupère la liste des élèves d'une classe pour afficher la grille de présence
func GetClassStudents(c *gin.Context) {
	db := middleware.GetDB(c)
	classID := c.Param("class_id")

	schema, exists := c.Get("school_schema")
	if !exists {
		schema = "school_espoir"
	}

	type StudentItem struct {
		ID        string `json:"student_id"`
		FirstName string `json:"first_name"`
		LastName  string `json:"last_name"`
	}

	var students []StudentItem
	query := fmt.Sprintf(`
		SELECT s.id, s.first_name, s.last_name
		FROM %s.students s
		JOIN %s.inscriptions i ON i.student_id = s.id
		WHERE i.class_id = ?
		ORDER BY s.last_name, s.first_name
	`, schema, schema)

	if err := db.Raw(query, classID).Scan(&students).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur lors du chargement des élèves"})
		return
	}

	c.JSON(http.StatusOK, students)
}

// GET /api/v1/teacher/courses/:course_id/students
// Récupère les élèves du cours concerné ET leurs présences déjà enregistrées
// --- Structures pour les réponses d'appel par cours ---
type StudentItem struct {
	ID        string `json:"id"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
}

type CourseStudentsResponse struct {
	Students    []StudentItem     `json:"students"`
	Attendances map[string]string `json:"attendances"`
}

func GetCourseStudents(c *gin.Context) {
	db := middleware.GetDB(c)
	courseID := c.Param("courseId")
	fmt.Println("Le course id recu", courseID)
	schema, exists := c.Get("school_schema")
	if !exists {
		schema = "school_espoir"
	}

	// 1. Récupération des élèves inscrits dans la classe liée à ce cours
	var students []StudentItem
	studentsQuery := fmt.Sprintf(`
		SELECT s.id, s.first_name, s.last_name
		FROM %s.students s
		JOIN %s.inscriptions i ON i.student_id = s.id
		JOIN %s.courses co ON co.class_id = i.class_id
		WHERE co.id = ?
		ORDER BY s.last_name ASC, s.first_name ASC
	`, schema, schema, schema)

	if err := db.Raw(studentsQuery, courseID).Scan(&students).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Erreur lors de la récupération des élèves: %s", err.Error())})
		return
	}

	if students == nil {
		students = []StudentItem{}
	}

	// 2. Récupération des présences déjà enregistrées pour ce cours
	type AttendanceRow struct {
		StudentID string `json:"student_id"`
		Status    string `json:"status"`
	}

	var attendanceRows []AttendanceRow
	attendanceQuery := fmt.Sprintf(`
		SELECT student_id, status 
		FROM %s.attendances 
		WHERE course_id = ?
	`, schema)

	_ = db.Raw(attendanceQuery, courseID).Scan(&attendanceRows).Error

	attendancesMap := make(map[string]string)
	for _, row := range attendanceRows {
		attendancesMap[row.StudentID] = row.Status
	}

	c.JSON(http.StatusOK, CourseStudentsResponse{
		Students:    students,
		Attendances: attendancesMap,
	})
}
