// models/audit_log.go
package models

import (
	"time"
)

type AuditLog struct {
	ID        uint      `gorm:"primaryKey"`
	UserID    *uint     `gorm:"index"`             // Nullable for anonymous actions
	Action    string    `gorm:"index"`             // e.g., "LOGIN", "LOGOUT", "PASSWORD_CHANGE"
	IPAddress string    `gorm:"size:45"`           // IPv4/IPv6
	UserAgent string    `gorm:"size:512"`
	Timestamp time.Time `gorm:"autoCreateTime"`
}
