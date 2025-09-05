package database

import (
	"fmt"

	"inventory-api/internal/models"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectAndMigrate(dbPath string) error {
	var err error
	DB, err = gorm.Open(sqlite.Open(dbPath), &gorm.Config{})
	if err != nil {
		return fmt.Errorf("connect db: %w", err)
	}

	if err := DB.AutoMigrate(&models.Category{}, &models.Item{}); err != nil {
		return fmt.Errorf("migrate: %w", err)
	}

	// seed a default category if none
	var count int64
	DB.Model(&models.Category{}).Count(&count)
	if count == 0 {
		DB.Create(&models.Category{Name: "General"})
	}
	return nil
}
