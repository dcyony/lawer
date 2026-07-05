package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"law-project/backend/internal/config"
	"law-project/backend/internal/database"
	"law-project/backend/internal/router"
	"law-project/backend/pkg/logger"
)

func main() {
	cfg := config.Load()
	log := logger.New(cfg.AppEnv)

	db, err := database.Open(cfg.Database)
	if err != nil {
		log.Error("database connection failed", slog.String("error", err.Error()))
		os.Exit(1)
	}

	if err := database.RunMigrations(db); err != nil {
		log.Error("database migration failed", slog.String("error", err.Error()))
		os.Exit(1)
	}
	if err := database.SeedAdmin(db); err != nil {
		log.Error("database seed failed", slog.String("error", err.Error()))
		os.Exit(1)
	}

	if err := os.MkdirAll(cfg.UploadDir, 0o755); err != nil {
		log.Error("upload directory initialization failed", slog.String("error", err.Error()))
		os.Exit(1)
	}

	engine := router.New(router.Dependencies{
		Config: cfg,
		DB:     db,
		Logger: log,
	})

	server := &http.Server{
		Addr:              ":" + cfg.HTTPPort,
		Handler:           engine,
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		log.Info("http server started", slog.String("addr", server.Addr))
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Error("http server failed", slog.String("error", err.Error()))
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	log.Info("http server shutting down")
	if err := server.Shutdown(ctx); err != nil {
		log.Error("http server shutdown failed", slog.String("error", err.Error()))
		os.Exit(1)
	}
}

