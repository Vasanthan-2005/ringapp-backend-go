// services/audit_logger.go
package services

import (
	"github.com/depixel/auth-service/internal/db"
	"github.com/depixel/auth-service/internal/models"
)

func LogAction(userID *uint, action, ip, userAgent string) {
	log := models.AuditLog{
		UserID:    userID,
		Action:    action,
		IPAddress: ip,
		UserAgent: userAgent,
	}
	db.DB.Create(&log)
}
