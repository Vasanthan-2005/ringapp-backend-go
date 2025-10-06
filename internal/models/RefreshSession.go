// models/RefreshSession.go
package models

import (
	"gorm.io/gorm"
)

type RefreshSession struct {
	gorm.Model
	UserID       uint   `gorm:"index"`
	RefreshToken string `gorm:"uniqueIndex"`
	UserAgent    string
	IPAddress    string
}
