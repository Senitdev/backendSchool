package controllers

import (
	"backendschool/middleware"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// --- DTOs ---
type CreateCourseInput struct {
	ClassID      string    `json:"class_id" binding:"required"`
	SubjectID    string    `json:"subject_id" binding:"required"`
	TeacherID    string    `json:"teacher_id" binding:"required"`
	RoomName     string    `json:"room_name"`
	StartTime    time.Time `json:"start_time" binding:"required"` // Ex: "2026-07-29T08:00:00Z"
	EndTime      time.Time `json:"end_time" binding:"required"`   // Ex: "2026-07-29T10:00:00Z"
	AcademicYear string    `json:"academic_year"`
}

type CourseItem struct {
	ID          string    `json:"id"`
	ClassID     string    `json:"class_id"`
	ClassName   string    `json:"class_name"`
	SubjectID   string    `json:"subject_id"`
	SubjectName string    `json:"subject_name"`
	TeacherID   string    `json:"teacher_id"`
	TeacherName string    `json:"teacher_name"`
	RoomName    string    `json:"room_name"`
	StartTime   time.Time `json:"start_time"`
	EndTime     time.Time `json:"end_time"`
}

// POST /api/v1/admin/courses
// Création d'une séance dans l'emploi du temps
func CreateCourse(c *gin.Context) {
	db := middleware.GetDB(c)
	var input CreateCourseInput

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	fmt.Printf("PAYLOAD RECU %v", input)
	schema, exists := c.Get("school_schema")
	if !exists {
		schema = "school_espoir"
	}

	// Validation basique des heures
	if !input.EndTime.After(input.StartTime) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "L'heure de fin doit être postérieure à l'heure de début"})
		return
	}

	targetTable := fmt.Sprintf("%s.courses", schema)

	query := fmt.Sprintf(`
		INSERT INTO %s (class_id, subject_id, teacher_id, room_name, start_time, end_time, created_at,academic_year)
		VALUES (?, ?, ?, ?, ?, ?, NOW(),?)
		RETURNING id
	`, targetTable)

	var newID string
	err := db.Raw(query, input.ClassID, input.SubjectID, input.TeacherID, input.RoomName, input.StartTime, input.EndTime, input.AcademicYear).Scan(&newID).Error

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Erreur lors de la création du cours: %s", err.Error())})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message":   "Séance ajoutée à l'emploi du temps avec succès",
		"course_id": newID,
	})
}

// GET /api/v1/schedule/class/:class_id
// Permet de consulter l'emploi du temps d'une classe (Admin / Élèves / Enseignants)
func GetClassSchedule(c *gin.Context) {
	db := middleware.GetDB(c)
	classID := c.Param("class_id")
	academicYear := c.Param("academic_year")

	schema, exists := c.Get("school_schema")
	if !exists {
		schema = "school_espoir"
	}

	query := fmt.Sprintf(`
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
			WHERE co.class_id = ? AND co.academic_year = ?
			ORDER BY co.start_time ASC
		`, schema, schema, schema, schema)

	var courses []CourseItem
	if err := db.Raw(query, classID, academicYear).Scan(&courses).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur lors de la récupération de l'emploi du temps de la classe"})
		return
	}

	c.JSON(http.StatusOK, courses)
}

// DELETE /api/v1/admin/courses/:course_id
// Annulation ou suppression d'un cours
func DeleteCourse(c *gin.Context) {
	db := middleware.GetDB(c)
	courseID := c.Param("course_id")

	schema, exists := c.Get("school_schema")
	if !exists {
		schema = "school_espoir"
	}

	query := fmt.Sprintf("DELETE FROM %s.courses WHERE id = ?", schema)
	if err := db.Exec(query, courseID).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Impossible de supprimer la séance"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Séance supprimée avec succès"})
}
