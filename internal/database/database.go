package database

import (
	"fmt"
	"log"

	"smart-security-residence-backend/internal/config"
	"smart-security-residence-backend/internal/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDatabase(cfg config.Config) {
	if cfg.DatabaseURL == "" {
		log.Fatal("DATABASE_URL is empty. Please check your .env file")
	}

	db, err := gorm.Open(
		postgres.New(postgres.Config{
			DSN:                  cfg.DatabaseURL,
			PreferSimpleProtocol: true,
		}),
		&gorm.Config{},
	)

	if err != nil {
		log.Fatal("Failed to connect to database: ", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		log.Fatal("Failed to get database instance: ", err)
	}

	if err := sqlDB.Ping(); err != nil {
		log.Fatal("Failed to ping database: ", err)
	}

	DB = db

	fmt.Println("Database connected successfully")

	autoMigrate()
}

func autoMigrate() {
	err := DB.AutoMigrate(
		&models.User{},
		&models.EmergencyAlert{},
		&models.SecurityReport{},
		&models.CameraDevice{},
		&models.CameraEvent{},
		&models.Notification{},
		&models.AuditLog{},
	)

	if err != nil {
		log.Fatal("Failed to migrate database: ", err)
	}

	fmt.Println("Database migration completed")

	if err != nil {
		log.Fatal("Failed to migrate database: ", err)
	}

	fmt.Println("Database migration completed")
}
