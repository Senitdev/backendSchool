package controllers

import (
	"backendschool/middleware"
	"backendschool/model"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// GET /api/v1/school-info
// Récupère les configurations de l'établissement courant
func GetSchoolInfo(c *gin.Context) {
	db := middleware.GetDB(c)
	schema, exists := c.Get("school_schema")
	if !exists {
		schema = "school_espoir"
	}

	var info model.SchoolInfo
	targetTable := fmt.Sprintf("%s.school_info", schema)

	err := db.Table(targetTable).Where("id = ?", "CONFIG").First(&info).Error
	if err != nil {
		c.JSON(http.StatusOK, model.SchoolInfo{ID: "CONFIG", Name: "Nouvel Établissement"})
		return
	}

	// 🔥 AJUSTEMENT ICI : Si un logo existe et qu'il commence par "/uploads"
	// On reconstruit l'URL complète absolue (ex: http://localhost:8080/uploads/...)
	if info.Logo != "" && info.Logo[0] == '/' {
		// On détecte si la requête est en HTTPS ou HTTP
		scheme := "http"
		if c.Request.TLS != nil || c.GetHeader("X-Forwarded-Proto") == "https" {
			scheme = "https"
		}

		// c.Request.Host contient le domaine + port (ex: localhost:8080)
		info.Logo = fmt.Sprintf("%s://%s%s", scheme, c.Request.Host, info.Logo)
	}

	c.JSON(http.StatusOK, info)
}

// POST /api/v1/school-info
// Sauvegarde ou met à jour les informations de l'établissement (Upsert)
// POST /api/v1/school-info
func SaveSchoolInfo(c *gin.Context) {
	db := middleware.GetDB(c)
	schema, exists := c.Get("school_schema")
	if !exists {
		schema = "school_espoir"
	}

	targetTable := fmt.Sprintf("%s.school_info", schema)

	// 1. Extraction des champs textuels du Formulaire
	name := c.PostForm("name")
	telephone := c.PostForm("telephone")
	email := c.PostForm("email")
	rccm := c.PostForm("rccm")
	ninea := c.PostForm("ninea")
	adresse := c.PostForm("adresse")
	operation := c.PostForm("operation")

	if name == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Le nom de l'école est requis"})
		return
	}

	// 2. Récupérer l'ancien logo existant pour ne pas l'écraser si aucun nouveau fichier n'est fourni
	var currentInfo model.SchoolInfo
	var logoURL string
	if err := db.Table(targetTable).Where("id = ?", "CONFIG").First(&currentInfo).Error; err == nil {
		logoURL = currentInfo.Logo
	}

	// 3. Gestion de l'upload du fichier image (si fourni)
	file, err := c.FormFile("logo_file")
	if err == nil && file != nil {
		// Crée un nom de fichier unique basé sur le schéma pour éviter les collisions
		filename := fmt.Sprintf("%s_logo_%d_%s", schema, time.Now().Unix(), file.Filename)

		// Définir le chemin de stockage local (Assure-toi que ce dossier existe sur ton serveur)
		uploadPath := fmt.Sprintf("./uploads/logos/%s", filename)

		// Sauvegarder le fichier physiquement sur le disque
		if errSave := c.SaveUploadedFile(file, uploadPath); errSave != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Échec de la sauvegarde du fichier image"})
			return
		}

		// L'URL publique accessible par le Front
		logoURL = fmt.Sprintf("/uploads/logos/%s", filename)
	}

	// 4. Préparation de la Map d'insertion/mise à jour
	data := map[string]interface{}{
		"id":         "CONFIG",
		"name":       name,
		"telephone":  telephone,
		"email":      email,
		"rccm":       rccm,
		"ninea":      ninea,
		"adresse":    adresse,
		"logo":       logoURL,
		"operation":  operation,
		"updated_at": time.Now(),
	}

	// 5. Exécution de l'Upsert
	var count int64
	db.Table(targetTable).Where("id = ?", "CONFIG").Count(&count)

	var errDb error
	if count > 0 {
		errDb = db.Table(targetTable).Where("id = ?", "CONFIG").Updates(data).Error
	} else {
		errDb = db.Table(targetTable).Create(data).Error
	}

	if errDb != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur SQL lors de l'enregistrement: " + errDb.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Configuration enregistrée", "logo_url": logoURL})
}
