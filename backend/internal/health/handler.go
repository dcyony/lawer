package health

import (
	"log/slog"
	"net/http"
	"os"
	"path/filepath"

	"law-project/backend/internal/config"
	"law-project/backend/internal/database"
	"law-project/backend/pkg/response"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type Handler struct {
	cfg    config.Config
	db     *gorm.DB
	logger *slog.Logger
}

func NewHandler(cfg config.Config, db *gorm.DB, logger *slog.Logger) *Handler {
	return &Handler{
		cfg:    cfg,
		db:     db,
		logger: logger,
	}
}

func (h *Handler) Health(c *gin.Context) {
	response.OK(c, gin.H{
		"status": "ok",
		"app":    h.cfg.AppName,
		"env":    h.cfg.AppEnv,
	})
}

func (h *Handler) Ready(c *gin.Context) {
	checks := gin.H{
		"database":   "ok",
		"upload_dir": "ok",
	}

	if err := database.Ping(h.db); err != nil {
		h.logger.Error("database readiness check failed", slog.String("error", err.Error()))
		checks["database"] = "failed"
		response.Error(c, http.StatusServiceUnavailable, 50001, "service is not ready", checks)
		return
	}

	if err := checkUploadDir(h.cfg.UploadDir); err != nil {
		h.logger.Error("upload directory readiness check failed", slog.String("error", err.Error()))
		checks["upload_dir"] = "failed"
		response.Error(c, http.StatusServiceUnavailable, 50002, "service is not ready", checks)
		return
	}

	response.OK(c, gin.H{
		"status": "ready",
		"checks": checks,
	})
}

func checkUploadDir(uploadDir string) error {
	if err := os.MkdirAll(uploadDir, 0o755); err != nil {
		return err
	}

	probePath := filepath.Join(uploadDir, ".readyz")
	if err := os.WriteFile(probePath, []byte("ok"), 0o644); err != nil {
		return err
	}
	return os.Remove(probePath)
}

