package database

import (
	"fmt"

	"law-project/backend/internal/models"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

const defaultAdminEmail = "admin@example.com"
const defaultAdminPassword = "Admin123456"

func SeedAdmin(db *gorm.DB) error {
	var count int64
	if err := db.Model(&models.User{}).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return nil
	}

	var adminRole models.Role
	if err := db.Where("code = ?", models.RoleAdmin).First(&adminRole).Error; err != nil {
		return fmt.Errorf("admin role not found: %w", err)
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(defaultAdminPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	admin := models.User{
		Name:         "管理员",
		Email:        defaultAdminEmail,
		PasswordHash: string(hash),
		Status:       models.UserStatusActive,
		Roles:        []models.Role{adminRole},
	}

	return db.Create(&admin).Error
}
