package router

import (
	"log/slog"

	"law-project/backend/internal/config"
	"law-project/backend/internal/health"
	"law-project/backend/internal/middleware"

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

	api := engine.Group("/api")
	api.GET("/healthz", healthHandler.Health)
	api.GET("/readyz", healthHandler.Ready)

	return engine
}

