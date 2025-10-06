package db

import (
	"log"
	"os"

	"github.com/depixel/auth-service/internal/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func Init() {
	dsn := os.Getenv("DB_URL")
	database, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	database.AutoMigrate(&models.User{}, &models.RefreshSession{}, &models.BlacklistedToken{}, &models.AuditLog{}, &models.UserData{})

	DB = database
}
