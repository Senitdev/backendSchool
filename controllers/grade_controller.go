package controllers

import (
	"backendschool/middleware"
	"backendschool/model"
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

// SubmitClassGrades - POST /api/grades/batch
// Crée l'évaluation si elle n'existe pas, puis insère ou met à jour les notes des élèves d'un coup
func SubmitClassGrades(c *gin.Context) {
	db := middleware.GetDB(c)
	schema, _ := c.Get("school_schema")
	if schema == nil || schema == "" {
		schema = "school_espoir"
	}

	var input model.BatchGradesInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	fmt.Printf("ID trouve%v", input)
	if input.ID > 0 {
		return // Si l'évaluation existe déjà, on délègue à la fonction de mise à jour
	}
	// 1. On récupère d'abord l'évaluation pour connaître son semestre et son année

	// (Important de filtrer par année pour ne pas bloquer le Semestre 1 de l'année prochaine !)
	var period model.Period
	err := db.Where("libelle = ? AND academic_year = ?", input.Period, input.AcademicYear).
		First(&period).Error

	// Si la période existe et qu'elle est verrouillée, on bloque
	if err == nil && period.IsLocked {
		c.JSON(http.StatusForbidden, gin.H{
			"error": "Saisie impossible. Les notes pour le " + period.Libelle + " sont verrouillées.",
		})
		return
	}
	// Parse de la date de l'évaluation
	parsedDate, err := time.Parse("2006-01-02", input.DateEval)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Format de date invalide (attendu: YYYY-MM-DD)"})
		return
	}

	// 1. Création de l'évaluation
	eval := model.Evaluation{
		ClassID:      input.ClassID,
		SubjectID:    input.SubjectID,
		TeacherID:    input.TeacherID,
		Title:        input.Title,
		Type:         input.Type,
		MaxScore:     20.0, // Par défaut sur 20
		Period:       input.Period,
		AcademicYear: input.AcademicYear,
		DateEval:     parsedDate,
	}

	evalTableName := fmt.Sprintf("%s.evaluations", schema)
	if err := db.Table(evalTableName).Create(&eval).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Impossible de créer l'évaluation"})
		return
	}

	// 2. Insertion des notes de chaque élève en boucle
	gradeTableName := fmt.Sprintf("%s.grades", schema)

	// On prépare une transaction ou une écriture directe
	for _, studentGrade := range input.Grades {
		grade := model.Grade{
			EvaluationID: eval.ID,
			StudentID:    studentGrade.StudentID,
			Score:        studentGrade.Score,
			IsAbsent:     studentGrade.IsAbsent,
			Comment:      studentGrade.Comment,
		}

		// En utilisant un upsert (ON CONFLICT) pour gérer la mise à jour si la note existe déjà
		query := fmt.Sprintf(`
			INSERT INTO %s (evaluation_id, student_id, score, is_absent, comment, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
			ON CONFLICT (evaluation_id, student_id) 
			DO UPDATE SET score = EXCLUDED.score, is_absent = EXCLUDED.is_absent, comment = EXCLUDED.comment, updated_at = CURRENT_TIMESTAMP
		`, gradeTableName)

		if err := db.Exec(query, grade.EvaluationID, grade.StudentID, grade.Score, grade.IsAbsent, grade.Comment).Error; err != nil {
			fmt.Println("❌ ERREUR INSERTION NOTE ÉLÈVE :", err)
			// On continue pour les autres élèves même si l'un pose problème (ou on peut tout annuler)
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"message":       "Notes enregistrées avec succès !",
		"evaluation_id": eval.ID,
	})
}

// GetEvaluationGrades - GET /api/evaluations/:id/grades
// Récupère la liste des notes d'une évaluation spécifique avec les infos des élèves
func GetEvaluationGrades(c *gin.Context) {
	db := middleware.GetDB(c)
	schema, _ := c.Get("school_schema")
	if schema == nil || schema == "" {
		schema = "school_espoir"
	}

	evalIDStr := c.Param("id")

	// 🛡️ SÉCURITÉ : On valide que le paramètre ID est bien un entier
	evalID, err := strconv.Atoi(evalIDStr)
	if err != nil || evalID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID d'évaluation manquant ou invalide"})
		return
	}

	type StudentGradeResponse struct {
		StudentID uint     `json:"student_id"`
		FirstName string   `json:"first_name"`
		LastName  string   `json:"last_name"`
		Score     *float64 `json:"score"`
		IsAbsent  bool     `json:"is_absent"`
		Comment   string   `json:"comment"`
	}

	var results []StudentGradeResponse

	query := fmt.Sprintf(`
		SELECT 
			s.id AS student_id,
			s.first_name,
			s.last_name,
			g.score,
			COALESCE(g.is_absent, false) AS is_absent,
			COALESCE(g.comment, '') AS comment
		FROM %[1]s.students s
		-- Utilisation de "inscriptions" à la place de "enrollments"
		JOIN %[1]s.inscriptions e ON e.student_id = s.id 
		JOIN %[1]s.evaluations ev ON ev.class_id = e.class_id AND ev.academic_year = e.academic_year
		LEFT JOIN %[1]s.grades g ON g.evaluation_id = ev.id AND g.student_id = s.id
		WHERE ev.id = ?
		ORDER BY s.last_name ASC, s.first_name ASC
	`, schema)

	if err := db.Raw(query, evalID).Scan(&results).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur lors de la récupération des notes"})
		return
	}

	c.JSON(http.StatusOK, results)
}

// GetEvaluationsHistory - GET /api/v1/config/evaluations
// Récupère l'historique des évaluations filtré par classe, matière et année scolaire
func GetEvaluationsHistory(c *gin.Context) {
	db := middleware.GetDB(c)
	schema, _ := c.Get("school_schema")
	if schema == nil || schema == "" {
		schema = "school_espoir"
	}

	classID := c.Query("class_id")
	subjectID := c.Query("subject_id")
	academicYear := c.Query("academic_year")

	if classID == "" || subjectID == "" || academicYear == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Les paramètres class_id, subject_id et academic_year sont requis"})
		return
	}

	type EvaluationResponse struct {
		ID           uint      `json:"id"`
		Title        string    `json:"title"`
		Type         string    `json:"type"`
		Period       string    `json:"period"`
		DateEval     time.Time `json:"date_eval"`
		MaxScore     float64   `json:"max_score"`
		AcademicYear string    `json:"academic_year"`
		IsLocked     bool      `json:"is_locked"`
		IsSubmitted  bool      `json:"is_submitted"`
	}

	var evaluations []EvaluationResponse

	query := fmt.Sprintf(`
		SELECT*
		FROM %[1]s.evaluations
		WHERE class_id = ? AND subject_id = ? AND academic_year = ?
		ORDER BY date_eval DESC
	`, schema)

	if err := db.Raw(query, classID, subjectID, academicYear).Scan(&evaluations).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur lors de la récupération de l'historique"})
		return
	}
	c.JSON(http.StatusOK, evaluations)
}

// DeleteEvaluation - DELETE /api/v1/config/evaluations/:id
// Supprime une évaluation et supprime en cascade toutes les notes associées dans la table grades
func DeleteEvaluation(c *gin.Context) {
	db := middleware.GetDB(c)
	schema, _ := c.Get("school_schema")
	if schema == nil || schema == "" {
		schema = "school_espoir"
	}

	evalIDStr := c.Param("id")
	evalID, err := strconv.Atoi(evalIDStr)
	if err != nil || evalID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID d'évaluation manquant ou invalide"})
		return
	}

	// 1. Commencer une transaction pour garantir la cohérence des données
	//	tx := db.Begin()

	// 2. Supprimer les notes associées à cette évaluation (grades)
	gradeTableName := fmt.Sprintf("%s.grades", schema)
	var isLocked bool
	checkLockQuery := fmt.Sprintf("SELECT COALESCE(is_locked, false) FROM %s WHERE id = ?", gradeTableName)

	// On utilise Raw et Scan car c'est une requête de lecture personnalisée
	if err := db.Raw(checkLockQuery, evalID).Scan(&isLocked).Error; err != nil {
		fmt.Println("❌ UpdateEvaluation - Impossible de vérifier le statut de verrouillage:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur lors de la vérification de la sécurité de l'évaluation"})
		return
	}
	if isLocked {
		fmt.Printf("🚫 UpdateEvaluation - Tentative de modification sur une évaluation verrouillée (ID: %d)\n", evalID)
		c.JSON(http.StatusForbidden, gin.H{
			"error": "Cette évaluation est verrouillée par l'administration. Aucune modification n'est autorisée.",
		})
		return
	}
	if err := db.Table(gradeTableName).Where("evaluation_id = ?", evalID).Delete(&model.Grade{}).Error; err != nil {
		//tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Impossible de supprimer les notes liées à l'évaluation"})
		return
	}

	// 3. Supprimer l'évaluation elle-même (evaluations)
	evalTableName := fmt.Sprintf("%s.evaluations", schema)
	if err := db.Table(evalTableName).Where("id = ?", evalID).Delete(&model.Evaluation{}).Error; err != nil {
		//tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Impossible de supprimer l'évaluation"})
		return
	}

	// Valider la transaction
	//	tx.Commit()

	c.JSON(http.StatusOK, gin.H{"message": "Évaluation et notes supprimées avec succès !"})
}

// UpdateEvaluation - PUT /api/v1/config/evaluations/:id
// / UpdateEvaluation - PUT /api/v1/config/evaluations/:id
// UpdateEvaluation - PUT /api/v1/config/evaluations/:id
// Met à jour les informations de l'évaluation ET les notes associées des élèves
func UpdateEvaluation(c *gin.Context) {
	db := middleware.GetDB(c)
	schema, _ := c.Get("school_schema")
	if schema == nil || schema == "" {
		schema = "school_espoir"
	}

	evalIDStr := c.Param("id")
	evalID, err := strconv.Atoi(evalIDStr)
	if err != nil || evalID <= 0 {
		fmt.Println("❌ UpdateEvaluation - ID invalide:", evalIDStr)
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID d'évaluation manquant ou invalide"})
		return
	}
	//verifier si l'evaluation n'est pas verrouiller avant de la modifier

	// Structure complète recevant l'évaluation ET les notes
	type StudentGradeInput struct {
		StudentID uint     `json:"student_id"`
		Score     *float64 `json:"score"` // Pointeur pour gérer les valeurs nulles (absents)
		IsAbsent  bool     `json:"is_absent"`
		Comment   string   `json:"comment"`
	}

	var input struct {
		Title    string              `json:"title"`
		Type     string              `json:"type"`
		DateEval string              `json:"date_eval"`
		MaxScore float64             `json:"max_score"`
		Period   string              `json:"period"`
		Grades   []StudentGradeInput `json:"grades"` // 👈 Le tableau des notes envoyé par Next.js
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		fmt.Println("❌ UpdateEvaluation - Échec du Binding JSON:", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("Données reçues invalides: %v", err)})
		return
	}

	// Parsing de la date
	if len(input.DateEval) > 10 {
		input.DateEval = input.DateEval[:10]
	}
	parsedDate, err := time.Parse("2006-01-02", input.DateEval)
	if err != nil {
		fmt.Printf("❌ UpdateEvaluation - Échec parsing date '%s': %v\n", input.DateEval, err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Format de date invalide (attendu: YYYY-MM-DD)"})
		return
	}

	// Début de la transaction SQL pour éviter les écritures partielles en cas d'erreur
	//tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			//	tx.Rollback()
		}
	}()
	evalTableName := fmt.Sprintf("%s.evaluations", schema)
	gradeTableName := fmt.Sprintf("%s.grades", schema)
	var isLocked bool
	checkLockQuery := fmt.Sprintf("SELECT COALESCE(is_locked, false) FROM %s WHERE id = ?", evalTableName)

	// On utilise Raw et Scan car c'est une requête de lecture personnalisée
	if err := db.Raw(checkLockQuery, evalID).Scan(&isLocked).Error; err != nil {
		fmt.Println("❌ UpdateEvaluation - Impossible de vérifier le statut de verrouillage:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur lors de la vérification de la sécurité de l'évaluation"})
		return
	}
	if isLocked {
		fmt.Printf("🚫 UpdateEvaluation - Tentative de modification sur une évaluation verrouillée (ID: %d)\n", evalID)
		c.JSON(http.StatusForbidden, gin.H{
			"error": "Cette évaluation est verrouillée par l'administration. Aucune modification n'est autorisée.",
		})
		return
	}
	// 1. Mettre à jour l'en-tête de l'évaluation
	evalQuery := fmt.Sprintf(`
		UPDATE %s 
		SET title = ?, type = ?, date_eval = ?, max_score = ?, period = ?
		WHERE id = ?
	`, evalTableName)

	if err := db.Exec(evalQuery, input.Title, input.Type, parsedDate, input.MaxScore, input.Period, evalID).Error; err != nil {
		//tx.Rollback()
		fmt.Println("❌ UpdateEvaluation - Échec de la mise à jour de l'évaluation:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Impossible de mettre à jour l'en-tête de l'évaluation"})
		return
	}

	// 2. Mettre à jour ou insérer les notes de chaque élève (ON CONFLICT)
	for _, g := range input.Grades {
		gradeQuery := fmt.Sprintf(`
			INSERT INTO %s (evaluation_id, student_id, score, is_absent, comment, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
			ON CONFLICT (evaluation_id, student_id) 
			DO UPDATE SET score = EXCLUDED.score, is_absent = EXCLUDED.is_absent, comment = EXCLUDED.comment, updated_at = CURRENT_TIMESTAMP
		`, gradeTableName)

		if err := db.Exec(gradeQuery, evalID, g.StudentID, g.Score, g.IsAbsent, g.Comment).Error; err != nil {
			//tx.Rollback()
			fmt.Printf("❌ UpdateEvaluation - Échec de l'enregistrement de la note pour l'élève %d: %v\n", g.StudentID, err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur lors de la mise à jour des notes des élèves"})
			return
		}
	}

	// Valider définitivement toutes les modifications
	if err := db.Commit().Error; err != nil {
		fmt.Println("❌ UpdateEvaluation - Échec du commit de la transaction:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Impossible de valider les modifications en base de données"})
		return
	}

	fmt.Printf("✅ Évaluation ID %d et toutes les notes associées mises à jour avec succès dans %s !\n", evalID, schema)
	c.JSON(http.StatusOK, gin.H{"message": "Évaluation et notes mises à jour avec succès !"})
}

// GetClassReportCards - GET /api/v1/classes/:id/report-cards
// GetClassReportCards - GET /api/v1/classes/:id/report-cards
func GetClassReportCards(c *gin.Context) {
	db := middleware.GetDB(c)
	schema, _ := c.Get("school_schema")
	if schema == nil || schema == "" {
		schema = "school_espoir"
	}

	classID := c.Param("id")
	academicYear := c.Query("academic_year")
	period := c.Query("period")

	if academicYear == "" || period == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Paramètres academic_year et period requis"})
		return
	}

	var className string
	err := db.Raw(fmt.Sprintf("SELECT name FROM %s.classes WHERE id = ?", schema), classID).Row().Scan(&className)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Classe non trouvée"})
		return
	}

	type SubjectReport struct {
		SubjectName string   `json:"subject_name"`
		Coef        float64  `json:"coef"`
		DevAvg      *float64 `json:"dev_avg"`
		ExamScore   *float64 `json:"exam_score"`
		FinalGrade  *float64 `json:"final_grade"`
		Comment     string   `json:"comment"`
	}

	type StudentReportCard struct {
		StudentID    uint            `json:"student_id"`
		FirstName    string          `json:"first_name"`
		LastName     string          `json:"last_name"`
		ClassName    string          `json:"class_name"`
		Period       string          `json:"period"`
		Year         string          `json:"academic_year"`
		Subjects     []SubjectReport `json:"subjects"`
		GeneralAvg   float64         `json:"general_avg"`
		TotalCoef    float64         `json:"total_coef"`
		Rank         int             `json:"rank"`
		IsExAequo    bool            `json:"is_ex_aequo"`
		ClassAvg     float64         `json:"class_avg"` // 👈 Ajout de la moyenne de la classe
		StudentCount int             `json:"student_count"`
	}

	var students []struct {
		ID        uint   `json:"id"`
		FirstName string `json:"first_name"`
		LastName  string `json:"last_name"`
	}
	studentsQuery := fmt.Sprintf(`
		SELECT s.id, s.first_name, s.last_name 
		FROM %[1]s.students s
		JOIN %[1]s.inscriptions r ON s.id = r.student_id
		WHERE r.class_id = ? AND r.academic_year = ? AND r.status = 'ACTIVE'
	`, schema)

	if err := db.Raw(studentsQuery, classID, academicYear).Scan(&students).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Impossible de charger les élèves"})
		return
	}

	var reportCards []StudentReportCard
	var totalClassSum float64 // Pour sommer toutes les moyennes
	var activeStudentsCount float64

	for _, student := range students {
		var subjectsReport []SubjectReport

		gradesQuery := fmt.Sprintf(`
			SELECT 
				sub.name as subject_name,
				cs.coefficient as coef,
				AVG(CASE WHEN e.type = 'DEVOIR' THEN g.score END) as dev_avg,
				MAX(CASE WHEN e.type = 'EXAMEN' THEN g.score END) as exam_score
			FROM %[1]s.class_subjects cs
			JOIN %[1]s.subjects sub ON cs.subject_id = sub.id
			LEFT JOIN %[1]s.evaluations e ON e.class_id = cs.class_id AND e.subject_id = cs.subject_id AND e.period = ? AND e.academic_year = ?
			LEFT JOIN %[1]s.grades g ON g.evaluation_id = e.id AND g.student_id = ? AND g.is_absent = false
			WHERE cs.class_id = ?
			GROUP BY sub.name, cs.coefficient
		`, schema)

		rows, err := db.Raw(gradesQuery, period, academicYear, student.ID, classID).Rows()
		if err != nil {
			continue
		}
		defer rows.Close()

		var totalGradePoints float64 = 0
		var totalCoef float64 = 0

		for rows.Next() {
			var r SubjectReport
			var rawDevAvg *float64
			var rawExamScore *float64

			if err := rows.Scan(&r.SubjectName, &r.Coef, &rawDevAvg, &rawExamScore); err != nil {
				continue
			}

			r.DevAvg = rawDevAvg
			r.ExamScore = rawExamScore

			if rawDevAvg != nil && rawExamScore != nil {
				final := (*rawDevAvg + *rawExamScore) / 2
				r.FinalGrade = &final
				totalGradePoints += final * r.Coef
				totalCoef += r.Coef
			} else if rawDevAvg != nil {
				r.FinalGrade = rawDevAvg
				totalGradePoints += *rawDevAvg * r.Coef
				totalCoef += r.Coef
			} else if rawExamScore != nil {
				r.FinalGrade = rawExamScore
				totalGradePoints += *rawExamScore * r.Coef
				totalCoef += r.Coef
			}

			if r.FinalGrade != nil {
				grade := *r.FinalGrade
				if grade >= 16 {
					r.Comment = "Excellent travail"
				} else if grade >= 14 {
					r.Comment = "Très bon travail"
				} else if grade >= 12 {
					r.Comment = "Assez bien"
				} else if grade >= 10 {
					r.Comment = "Passable"
				} else {
					r.Comment = "Insuffisant, doit redoubler d'efforts"
				}
			} else {
				r.Comment = "Aucune note"
			}

			subjectsReport = append(subjectsReport, r)
		}

		var generalAvg float64 = 0
		if totalCoef > 0 {
			generalAvg = totalGradePoints / totalCoef
			totalClassSum += generalAvg
			activeStudentsCount++
		}

		reportCards = append(reportCards, StudentReportCard{
			StudentID:  student.ID,
			FirstName:  student.FirstName,
			LastName:   student.LastName,
			ClassName:  className,
			Period:     period,
			Year:       academicYear,
			Subjects:   subjectsReport,
			GeneralAvg: generalAvg,
			TotalCoef:  totalCoef,
		})
	}

	// 🧮 Calcul de la moyenne de la classe
	var classAvg float64 = 0
	if activeStudentsCount > 0 {
		classAvg = totalClassSum / activeStudentsCount
	}

	// 🏆 Classement et injection de la moyenne de classe pour tout le monde
	sort.Slice(reportCards, func(i, j int) bool {
		return reportCards[i].GeneralAvg > reportCards[j].GeneralAvg
	})

	for i := 0; i < len(reportCards); i++ {
		rank := i + 1
		isExAequo := false

		if i > 0 && reportCards[i].GeneralAvg == reportCards[i-1].GeneralAvg {
			rank = reportCards[i-1].Rank
			isExAequo = true
			reportCards[i-1].IsExAequo = true
		}

		reportCards[i].Rank = rank
		reportCards[i].IsExAequo = isExAequo
		reportCards[i].ClassAvg = classAvg // 👈 Chaque élève a maintenant accès à la moyenne de classe
		reportCards[i].StudentCount = int(activeStudentsCount)
	}

	sort.Slice(reportCards, func(i, j int) bool {
		return reportCards[i].LastName < reportCards[j].LastName
	})

	c.JSON(http.StatusOK, reportCards)
}
