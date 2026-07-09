package router

import (
	"log/slog"
	"strconv"

	"lawer/backend/internal/audit"
	"lawer/backend/internal/audithandler"
	"lawer/backend/internal/auth"
	"lawer/backend/internal/casepkg"
	"lawer/backend/internal/debtor"
	"lawer/backend/internal/config"
	"lawer/backend/internal/dashboard"
	"lawer/backend/internal/document"
	"lawer/backend/internal/health"
	"lawer/backend/internal/middleware"
	"lawer/backend/internal/models"
	"lawer/backend/internal/party"
	"lawer/backend/internal/task"
	"lawer/backend/internal/timeline"
	"lawer/backend/internal/user"
	jwtpkg "lawer/backend/pkg/jwt"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type Dependencies struct {
	Config config.Config
	DB     *gorm.DB
	Logger *slog.Logger
}

func New(deps Dependencies) *gin.Engine {
	if deps.Config.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	engine := gin.New()
	engine.Use(gin.Recovery())
	engine.Use(middleware.RequestLogger(deps.Logger))

	healthHandler := health.NewHandler(deps.Config, deps.DB, deps.Logger)
	engine.GET("/healthz", healthHandler.Health)
	engine.GET("/readyz", healthHandler.Ready)

	jwtManager := jwtpkg.NewManager(deps.Config.JWTSecret, deps.Config.JWTAccessHours, deps.Config.JWTRefreshHours)
	auditService := audit.NewService(deps.DB)

	authService := auth.NewService(deps.DB, jwtManager, auditService)
	authHandler := auth.NewHandler(authService)

	userService := user.NewService(deps.DB, auditService)
	userHandler := user.NewHandler(userService)

	caseService := casepkg.NewService(deps.DB, auditService)
	caseHandler := casepkg.NewHandler(caseService)

	debtorService := debtor.NewService(deps.DB)
	debtorHandler := debtor.NewHandler(debtorService)

	partyService := party.NewService(deps.DB)
	partyHandler := party.NewHandler(partyService)

	taskService := task.NewService(deps.DB, auditService)
	taskHandler := task.NewHandler(taskService)

	timelineService := timeline.NewService(deps.DB)
	timelineHandler := timeline.NewHandler(timelineService)

	maxUploadMB, _ := strconv.ParseInt(deps.Config.MaxUploadSizeMB, 10, 64)
	documentService := document.NewService(deps.DB, auditService, deps.Config.UploadDir, maxUploadMB)
	documentHandler := document.NewHandler(documentService)

	dashboardService := dashboard.NewService(deps.DB)
	dashboardHandler := dashboard.NewHandler(dashboardService)

	auditListService := audithandler.NewService(deps.DB)
	auditListHandler := audithandler.NewHandler(auditListService)

	api := engine.Group("/api")
	api.GET("/healthz", healthHandler.Health)
	api.GET("/readyz", healthHandler.Ready)

	authGroup := api.Group("/auth")
	{
		authGroup.POST("/login", authHandler.Login)
		authGroup.POST("/refresh", authHandler.Refresh)
		authGroup.POST("/logout", middleware.Auth(jwtManager), authHandler.Logout)
		authGroup.GET("/me", middleware.Auth(jwtManager), authHandler.Me)
	}

	protected := api.Group("")
	protected.Use(middleware.Auth(jwtManager))
	{
		users := protected.Group("/users")
		users.Use(middleware.RequireRoles(models.RoleAdmin))
		{
			users.GET("", userHandler.List)
			users.POST("", userHandler.Create)
			users.GET("/:id", userHandler.Get)
			users.PUT("/:id", userHandler.Update)
			users.POST("/:id/reset-password", userHandler.ResetPassword)
		}

		cases := protected.Group("/cases")
		{
			cases.GET("", caseHandler.List)
			cases.POST("", caseHandler.Create)
			cases.GET("/import-template", middleware.RequireRoles(models.RoleAdmin), caseHandler.ImportTemplate)
			cases.POST("/import-preview", middleware.RequireRoles(models.RoleAdmin), caseHandler.ImportPreview)
			cases.POST("/import", middleware.RequireRoles(models.RoleAdmin), caseHandler.Import)
			cases.GET("/import-batches", middleware.RequireRoles(models.RoleAdmin), caseHandler.ListImportBatches)
			cases.POST("/batch-close", middleware.RequireRoles(models.RoleAdmin), caseHandler.BatchClose)
			cases.POST("/batch-assign", middleware.RequireRoles(models.RoleAdmin), caseHandler.BatchAssign)
			cases.PATCH("/repayment-installments/:id", caseHandler.RecordInstallmentPayment)

			cases.GET("/:id", caseHandler.Get)
			cases.PUT("/:id", caseHandler.Update)
			cases.DELETE("/:id", caseHandler.Delete)
			cases.POST("/:id/transitions", caseHandler.Transition)
			cases.GET("/:id/communications", caseHandler.ListCommunications)
			cases.POST("/:id/communications", caseHandler.CreateCommunication)
			cases.GET("/:id/mediations", caseHandler.ListMediations)
			cases.GET("/:id/repayment-plans", caseHandler.ListRepaymentPlans)
			cases.POST("/:id/repayment-plans", caseHandler.CreateRepaymentPlan)
			cases.GET("/:id/enforcements", caseHandler.ListEnforcements)

			cases.GET("/:id/members", caseHandler.ListMembers)
			cases.POST("/:id/members", caseHandler.AddMember)
			cases.PUT("/:id/members/:userId", caseHandler.UpdateMember)
			cases.DELETE("/:id/members/:userId", caseHandler.RemoveMember)

			cases.GET("/:id/parties", partyHandler.List)
			cases.POST("/:id/parties", partyHandler.Create)

			cases.GET("/:id/tasks", taskHandler.ListByCase)
			cases.POST("/:id/tasks", taskHandler.Create)

			cases.GET("/:id/events", timelineHandler.List)
			cases.POST("/:id/events", timelineHandler.Create)

			cases.GET("/:id/documents", documentHandler.List)
			cases.POST("/:id/documents", documentHandler.Upload)
		}

		protected.GET("/debtors", debtorHandler.List)
		protected.POST("/debtors", debtorHandler.Create)
		protected.GET("/debtors/:id", debtorHandler.Get)
		protected.PUT("/debtors/:id", debtorHandler.Update)
		protected.DELETE("/debtors/:id", debtorHandler.Delete)

		protected.PUT("/parties/:id", partyHandler.Update)
		protected.DELETE("/parties/:id", partyHandler.Delete)

		protected.GET("/tasks", taskHandler.ListCenter)
		protected.PUT("/tasks/:id", taskHandler.Update)
		protected.POST("/tasks/:id/complete", taskHandler.Complete)
		protected.DELETE("/tasks/:id", taskHandler.Delete)

		protected.GET("/documents/:id/download", documentHandler.Download)
		protected.DELETE("/documents/:id", documentHandler.Delete)

		protected.GET("/dashboard/summary", dashboardHandler.Summary)
		protected.GET("/dashboard/my-tasks", dashboardHandler.MyTasks)
		protected.GET("/dashboard/upcoming-trials", dashboardHandler.UpcomingTrials)

		auditLogs := protected.Group("/audit-logs")
		auditLogs.Use(middleware.RequireRoles(models.RoleAdmin))
		auditLogs.GET("", auditListHandler.List)
	}

	return engine
}
