package seed

import (
	"log"
	"mini-backend-api/config"
	"mini-backend-api/models"
	"mini-backend-api/utils"

	"strings"

	"gorm.io/gorm"
)

func SeedDefaultAdmin(db *gorm.DB) {
	email := strings.ToLower(strings.TrimSpace(config.SeedAdminEmail))
	password := strings.TrimSpace(config.SeedAdminPassword)
	name := strings.TrimSpace(config.SeedAdminName)

	if email == "" || password == "" {
		return
	}

	var count int64
	if err := db.Model(&models.User{}).
		Where("email = ?", email).
		Count(&count).Error; err != nil {

		log.Printf("failed to check default admin: %v", err)
		return
	}

	if count > 0 {
		return
	}

	hashedPassword, err := utils.HashPassword(password)
	if err != nil {
		log.Printf("failed to hash default admin password: %v", err)
		return
	}

	admin := models.User{
		Name:     name,
		Email:    email,
		Password: hashedPassword,
		Role:     "admin",
	}

	if err := db.Create(&admin).Error; err != nil {
		log.Printf("failed to seed default admin: %v", err)
		return
	}

	log.Printf("default admin seeded: %s", email)
}
