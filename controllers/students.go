package controllers

import (
	"backendschool/middleware"
	"backendschool/model"
	"net/http"

	"github.com/gin-gonic/gin"
)

// GET /api/v1/students
func GetStudentsList(c *gin.Context) {
	db := middleware.GetDB(c)

	classID := c.Query("class_id")
	academicYear := c.Query("academic_year")

	// On monte une requête avec une jointure pour récupérer la classe actuelle de l'inscription
	type StudentRow struct {
		ID           uint   `json:"id"`
		FirstName    string `json:"first_name"`
		LastName     string `json:"last_name"`
		DateOfBirth  string `json:"date_of_birth"`
		PlaceOfBirth string `json:"place_of_birth"`
		Gender       string `json:"gender"`
		ParentName   string `json:"parent_name"`
		ParentPhone  string `json:"parent_phone"`
		ClassName    string `json:"class_name"`
		ClassID      uint   `json:"class_id"`
		AcademicYear string `json:"academic_year"`
		Status       string `json:"status"`
	}

	var results []StudentRow

	query := db.Table("students s").
		Select("s.id, s.first_name, s.last_name, s.date_of_birth, s.place_of_birth, s.gender, s.parent_name, s.parent_phone, c.name as class_name, i.class_id, i.academic_year, i.status").
		Joins("JOIN inscriptions i ON i.student_id = s.id").
		Joins("JOIN classes c ON c.id = i.class_id")

	if classID != "" {
		query = query.Where("i.class_id = ?", classID)
	}
	if academicYear != "" {
		query = query.Where("i.academic_year = ?", academicYear)
	}

	if err := query.Scan(&results).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur lors de la récupération des élèves"})
		return
	}

	c.JSON(http.StatusOK, results)
}

// PUT /api/v1/students/:id
func UpdateStudent(c *gin.Context) {
	db := middleware.GetDB(c)
	id := c.Param("id")

	var input model.Student
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := db.Table("students").Where("id = ?", id).Updates(&input).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Impossible de modifier l'élève"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "État civil mis à jour avec succès"})
}

// DELETE /api/v1/students/:id
func DeleteStudent(c *gin.Context) {
	db := middleware.GetDB(c)
	id := c.Param("id")

	if err := db.Table("students").Where("id = ?", id).Delete(&model.Student{}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur lors de la suppression"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Élève supprimé définitivement"})
}
