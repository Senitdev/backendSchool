package main

import (
	"backendschool/controllers"
	"backendschool/middleware"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	// 1. Connexion à PostgreSQL (Pool global)
	dsn := "host=localhost user=postgres password=toure dbname=scolaires_saas port=5432 sslmode=disable"
	globalDB, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("Échec de la connexion à la base de données : %v", err)
	}

	r := gin.Default()

	// Configuration CORS globale (essentielle pour Next.js)
	r.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Tenant-ID")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	})
	r.Static("/uploads", "./uploads")
	// 2. Route Publique d'Authentification (Pas besoin de middleware de tenant ni de JWT ici)
	r.POST("/api/v1/auth/login", controllers.Login(globalDB))

	// 3. Espace École Sécurisé
	schoolSpace := r.Group("/api/v1")
	// L'ordre des middlewares est important :
	// D'abord on valide qui est l'utilisateur (Auth), puis on bascule sur son schéma PostgreSQL (Tenant)
	schoolSpace.Use(middleware.AuthMiddleware())
	schoolSpace.Use(middleware.TenantDatabaseInject(globalDB))

	{
		//endpoint role et droit
		// Endpoints Rôles & Permissions
		schoolSpace.GET("/roles/:id/permissions", controllers.GetRolePermissions)
		schoolSpace.PUT("/roles/:id/permissions", controllers.UpdateRolePermissions)

		// Endpoints Utilisateurs
		schoolSpace.POST("/users", controllers.CreateUser)
		schoolSpace.GET("/users", controllers.GetUsers)
		schoolSpace.PUT("/users/:id", controllers.UpdateUser)
		schoolSpace.DELETE("/users/:id", controllers.DeleteUser)
		//GET ROLE
		schoolSpace.GET("/roles", controllers.GetRoles)
		// Endpoints Caisse & Finance
		schoolSpace.POST("/finance/payments", controllers.CreateStudentPayment)
		schoolSpace.POST("/finance/expenses", controllers.CreateExpense)

		// Endpoints Élèves & Inscriptions
		schoolSpace.POST("/students/inscriptions", controllers.RegisterStudent)
		schoolSpace.GET("/students", controllers.GetStudentsList)
		schoolSpace.PUT("/students/:id", controllers.UpdateStudent)
		schoolSpace.GET("/students/impayes", controllers.GetImpayesList)
		schoolSpace.DELETE("/students/:id", controllers.DeleteStudent)

		// Endpoints Info École / Établissement
		schoolSpace.GET("/school/info", controllers.GetSchoolInfo)
		schoolSpace.POST("/school/info", controllers.SaveSchoolInfo)

		//endpoint Paiement et mensualite
		schoolSpace.POST("/payments", controllers.CreateStudentPayment)                            // Déjà présent
		schoolSpace.GET("/payments/student/:inscription_id", controllers.GetStudentPaymentsStatus) // Le nouveau lecteur de situation
		schoolSpace.GET("/payments/report", controllers.GetPaymentsReport)
		//report paiement inscription
		schoolSpace.GET("/inscription/report", controllers.GetInscriptionsReport)
		//depenses
		// --- NOUVELLES ROUTES : DÉCAISSEMENTS / DÉPENSES ---
		schoolSpace.POST("/expenses/create", controllers.CreateExpense) // Enregistrer un décaissement
		schoolSpace.GET("/expenses/history", controllers.GetExpensesHistory)
		schoolSpace.DELETE("/expenses/:id", controllers.DeleteExpense)
		//divers recette
		schoolSpace.POST("/receipts/create", controllers.CreateReceipt) // Enregistrer un encaissement
		schoolSpace.GET("/receipts/history", controllers.GetReceiptsHistory)
		schoolSpace.DELETE("/receipts/:id", controllers.DeleteReceipt)
		// 4. Sous-groupe de Configuration (Hérite automatiquement d'AuthMiddleware et TenantDatabaseInject)
		schoolSpace.GET("/dashboard/stats", controllers.GetDashboardStats)
		//closing caisse et reporting
		schoolSpace.GET("/cash/closing-status", controllers.GetCurrentDayStatus)
		//closing caisse v2
		schoolSpace.GET("/cashv2/closing-status", controllers.GetCurrentDayStatus2)
		schoolSpace.POST("/cash/close", controllers.SaveCashClosing)
		//close caisse version corriger pour valider cote intendante
		// Côté Comptable
		schoolSpace.POST("/cash/close-session", controllers.CloseCashierSession)
		//intendance
		// Côté Intendant
		schoolSpace.GET("/cash/pending-transfers", controllers.GetPendingTransfers)
		schoolSpace.PUT("/cash/transfers/:id/validate", controllers.ValidateTransfer)
		schoolSpace.POST("/cash/bank-deposit", controllers.CreateBankDeposit)
		schoolSpace.GET("/cash/summary", controllers.GetCashSummary)
		//historique des transfert
		schoolSpace.GET("intendance/transfers", controllers.GetIntendanceTransfers)
		//Teacher paiement
		schoolSpace.GET("/teachers", controllers.GetTeachers)
		schoolSpace.POST("/teachers/hours", controllers.AddTeacherHours)
		schoolSpace.GET("/teachers/preview-payroll", controllers.PreviewPayroll)
		schoolSpace.POST("/teachers/pay", controllers.ProcessSalaryPayment)
		//add teacher
		schoolSpace.POST("/teachers", controllers.CreateTeacher)
		// Emploi du Temps (Gestion par le secrétariat / admin)
		schoolSpace.POST("/courses", controllers.CreateCourse)
		schoolSpace.GET("/enseignant/courses/:courseId/students", controllers.GetCourseStudents)
		schoolSpace.DELETE("/courses/:course_id", controllers.DeleteCourse)
		// 2. CONSULTATION COMMUNE (CLASSE)
		// Consultation de son planning propre & élèves
		schoolSpace.GET("/teacher/schedule", controllers.GetTeacherSchedule)
		schoolSpace.GET("/classes/:class_id/students", controllers.GetClassStudents)
		schoolSpace.GET("/schedule/class/:class_id/:academic_year", controllers.GetClassSchedule)
		//cahier et text, Appel
		schoolSpace.POST("/teacher/textbook", controllers.SaveTextbookEntry)             //Enregistrer ou mettre à jour le cahier de texte d'une séance.
		schoolSpace.GET("/enseignant/textbook/:course_id", controllers.GetTextbookEntry) //Récupérer le contenu du cahier de texte pour un cours donné..
		schoolSpace.POST("/enseignant/attendance", controllers.SubmitAttendance)         //Valider l'appel de toute la classe pour une séance.
		schoolSpace.GET("/attendance/:course_id", controllers.GetCourseAttendance)       //Récupérer la liste des présences déjà saisies pour une séance.
		configGroup := schoolSpace.Group("/config")

		{
			// Comptes caisse
			configGroup.GET("/cash-accounts", controllers.GetCashAccounts)
			configGroup.POST("/cash-accounts", controllers.SaveCashAccount)

			// Classes
			configGroup.GET("/classes", controllers.GetClasses)
			//montre le nbre d'inscrits par classe etc
			configGroup.GET("/classes/details", controllers.GetClassedetails)
			configGroup.POST("/classes", controllers.SaveClass)
			configGroup.DELETE("/classes/:id", controllers.DeleteClass)
			// Matières

			// 1. Catalogue des matières
			configGroup.POST("/subjects", controllers.CreateSubject)
			configGroup.GET("/subjects", controllers.GetSubjects)
			configGroup.DELETE("subjects/:id", controllers.DeleteSubject)
			configGroup.PUT("subjects/:id", controllers.UpdateSubject)
			// 2. Gestion des matières par classe
			configGroup.POST("/classes/:class_id/subjects", controllers.AssignSubjectToClass)
			configGroup.GET("/classes/:class_id/subjects", controllers.GetClassProgram)
			configGroup.DELETE("/matieres/:class_id/subjects/:id", controllers.DeleteSubject)
			//Evaluations
			configGroup.POST("/evaluations", controllers.SubmitClassGrades)
			configGroup.GET("/evaluations", controllers.GetEvaluationsHistory)
			configGroup.GET("/evaluations/:id/grades", controllers.GetEvaluationGrades)
			configGroup.DELETE("/evaluations/:id", controllers.DeleteEvaluation)
			configGroup.PUT("/evaluations/:id", controllers.UpdateEvaluation)
			//configGroup.DELETE("/evaluations/:id", controllers.DeleteEvaluation)
			//bulletin

			configGroup.GET("/classes/report/:id/report-cards", controllers.GetClassReportCards)
			//configuration des periodes
			configGroup.GET("/periode", controllers.GetPeriods)
			configGroup.POST("/periode", controllers.CreatePeriod)
			configGroup.DELETE("/periode/:id", controllers.DeletePeriod)
			configGroup.PUT("/periode/:id", controllers.UpdatePeriod)
		}

	}

	// 5. Lancement du serveur (TOUJOURS à la toute fin du main)
	r.Run(":8080")
}
