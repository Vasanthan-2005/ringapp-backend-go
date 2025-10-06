// internal/handlers/audit.go
package handlers

import (
	"github.com/depixel/auth-service/internal/db"
	"github.com/depixel/auth-service/internal/models"
	"github.com/gofiber/fiber/v2"
)

func GetAuditLogs(c *fiber.Ctx) error {
	var logs []models.AuditLog
	if err := db.DB.Order("timestamp desc").Find(&logs).Error; err != nil {
		return c.Status(500).SendString("Failed to fetch logs")
	}
	return c.JSON(logs)
}
