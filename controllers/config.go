package controllers

import (
	"backendschool/middleware"
	"backendschool/model"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

// ===========================================================================
// 1. MANAGEMENT DES COMPTES DE CAISSE (FINANCE CONFIG)
// ===========================================================================

type CashAccountInput struct {
	ID          uint   `json:"id"`                              // Utile pour la modification (PUT)
	Name        string `json:"name" binding:"required"`         // Ex: "Caisse Liquide Secrétariat", "Compte Wave"
	AccountType string `json:"account_type" binding:"required"` // 'CASH', 'BANK', 'MOBILE_MONEY'
	IsDefault   bool   `json:"is_default"`
}

// POST & PUT /api/v1/config/cash-accounts
func SaveCashAccount(c *gin.Context) {
	db := middleware.GetDB(c)
	var input CashAccountInput

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Si ce compte est défini comme par défaut, on enlève l'ancien compte par défaut d'abord
	if input.IsDefault {
		db.Model(&model.CashAccount{}).Where("is_default = ?", true).Update("is_default", false)
	}

	account := model.CashAccount{
		Name:        input.Name,
		AccountType: input.AccountType,
		IsDefault:   input.IsDefault,
	}

	// Gestion Upsert (Création ou Mise à jour)
	if input.ID != 0 {
		account.ID = input.ID
		if err := db.Model(&account).Updates(account).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Impossible de mettre à jour le compte"})
			return
		}
	} else {
		// Par défaut à la création, le solde est à 0.00
		account.Balance = 0.00
		if err := db.Create(&account).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Impossible de créer le compte"})
			return
		}
	}

	c.JSON(http.StatusOK, gin.H{"message": "Compte de caisse enregistré", "data": account})
}

// GET /api/v1/config/cash-accounts
func GetCashAccounts(c *gin.Context) {
	db := middleware.GetDB(c)
	var accounts []model.CashAccount

	if err := db.Order("id asc").Find(&accounts).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, accounts)
}

// ===========================================================================
// 2. MANAGEMENT DES CLASSES & TARIFS
// ===========================================================================

type ClassInput struct {
	ID                 uint    `json:"id"`
	Name               string  `json:"name" binding:"required"` // Ex: "CI", "3ème A", "Terminale S"
	BaseMonthlyFee     float64 `json:"base_monthly_fee" binding:"required,gte=0"`
	BaseInscriptionFee float64 `json:"base_inscription_fee" binding:"required,gte=0"`
}

// POST & PUT /api/v1/config/classes
func SaveClass(c *gin.Context) {
	db := middleware.GetDB(c)
	var input ClassInput

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	class := model.Class{
		Name:               input.Name,
		BaseMonthlyFee:     input.BaseMonthlyFee,
		BaseInscriptionFee: input.BaseInscriptionFee,
	}

	if input.ID != 0 {
		class.ID = input.ID
		if err := db.Model(&class).Updates(class).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur lors de la modification de la classe"})
			return
		}
	} else {
		if err := db.Table("classes").Create(&class).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur lors de la création de la classe"})
			return
		}
	}

	c.JSON(http.StatusOK, gin.H{"message": "Classe enregistrée avec succès", "data": class})
}

// delete
// DELETE /api/v1/config/classes/:id
func DeleteClass(c *gin.Context) {
	db := middleware.GetDB(c)
	id := c.Param("id")

	// On vérifie si la classe existe et on la supprime
	if err := db.Table("classes").Where("id = ?", id).Delete(&model.Class{}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Impossible de supprimer la classe (vérifiez si des élèves y sont inscrits)"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Classe supprimée avec succès"})
}

// GET /api/v1/config/classes
func GetClasses(c *gin.Context) {
	db := middleware.GetDB(c)
	var classes []model.Class

	// On précharge les professeurs assignés si nécessaire avec Preload
	if err := db.Order("name asc").Find(&classes).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, classes)
}

// ===========================================================================
// 3. MANAGEMENT DES MATIERES (SUBJECTS)
// ===========================================================================
// GET /api/v1/config/classes
type ClassResponse struct {
	ID           uint   `json:"id"`
	Name         string `json:"name"`
	Level        string `json:"level"`
	StudentCount int    `json:"student_count"` // SQL va remplir ce champ
	SubjectCount int    `json:"subject_count"` // Et celui-ci
}

func GetClassedetails(c *gin.Context) {
	db := middleware.GetDB(c)
	schema, _ := c.Get("school_schema")
	if schema == nil || schema == "" {
		schema = "school_espoir"
	}

	var results []ClassResponse

	// Requête SQL optimisée avec jointures et groupements pour compter en une seule fois
	query := fmt.Sprintf(`
		SELECT 
			c.id, 
			c.name, 
			COUNT(DISTINCT s.id) as student_count,
			COUNT(DISTINCT cs.id) as subject_count
		FROM %[1]s.classes c
		LEFT JOIN %[1]s.inscriptions s ON s.class_id = c.id
		LEFT JOIN %[1]s.class_subjects cs ON cs.class_id = c.id AND cs.academic_year = '2026-2027'
		GROUP BY c.id, c.name
		ORDER BY c.name ASC
	`, schema)

	if err := db.Raw(query).Scan(&results).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur lors de la récupération des classes"})
		return
	}

	c.JSON(http.StatusOK, results)
}
