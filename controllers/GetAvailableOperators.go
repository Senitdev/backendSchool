package controllers

import (
	"backendschool/middleware"
	"backendschool/model"
	"net/http"

	"github.com/gin-gonic/gin"
)

// GET /api/v1/roles/operators
func GetAvailableOperators(c *gin.Context) {
	db := middleware.GetDB(c)
	var operators []model.Operator

	if err := db.Order("module asc, name asc").Find(&operators).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, operators)
}
