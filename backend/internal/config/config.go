package config

import (
	"os"
)

type Config struct {
	AppEnv          string
	AppName         string
	HTTPPort        string
	UploadDir       string
	MaxUploadSizeMB string
	JWTSecret       string
	Database        DatabaseConfig
}

type DatabaseConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	Name     string
	SSLMode  string
}

func Load() Config {
	return Config{
		AppEnv:          env("APP_ENV", "development"),
		AppName:         env("APP_NAME", "law-case-manager"),
		HTTPPort:        env("HTTP_PORT", "8080"),
		UploadDir:       env("UPLOAD_DIR", "./uploads"),
		MaxUploadSizeMB: env("MAX_UPLOAD_SIZE_MB", "50"),
		JWTSecret:       env("JWT_SECRET", "change-me-in-production"),
		Database: DatabaseConfig{
			Host:     env("DATABASE_HOST", "localhost"),
			Port:     env("DATABASE_PORT", "5432"),
			User:     env("DATABASE_USER", "law"),
			Password: env("DATABASE_PASSWORD", "law_password"),
			Name:     env("DATABASE_NAME", "law_case_manager"),
			SSLMode:  env("DATABASE_SSLMODE", "disable"),
		},
	}
}

func env(key string, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}

