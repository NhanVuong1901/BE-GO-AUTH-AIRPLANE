package database

import (
	"log"
	"mini-backend-api/config"
	"mini-backend-api/models"
	"mini-backend-api/seed"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func Connect() *gorm.DB {
	db, err := gorm.Open(mysql.Open(config.MySQLDSN()), &gorm.Config{})
	if err != nil {
		log.Fatalf("failed to connect MySQL database: %v", err)
	}

	if err := db.AutoMigrate(&models.User{}); err != nil {
		log.Fatalf("failed to run database migration: %v", err)
	}

	seed.SeedDefaultAdmin(db)

	return db
}
