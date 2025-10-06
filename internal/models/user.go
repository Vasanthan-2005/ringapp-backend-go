package models

import (
	"time"
)

type User struct {
	ID                uint   `gorm:"primaryKey"`
	Email             string `gorm:"uniqueIndex;not null"`
	PasswordHash      string `gorm:"not null"`
	FirstName         string `gorm:"not null"`
	LastName          string `gorm:"not null"`
	PhoneNumber       string `gorm:"not null"`
	CountryCode       string `gorm:"not null"`
	IsEmailVerified   bool   `gorm:"not null"`
	VerificationToken string `gorm:"not null"`
	ResetToken        string
	ResetTokenExp     time.Time
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

type UserData struct {
	Gender      string    `json:"gender"`
	Height      float64   `json:"height"`
	Weight      float64   `json:"weight"`
	DateOfBirth time.Time `json:"date_of_birth"`
	UserID      uint      `json:"user_id"`
}
