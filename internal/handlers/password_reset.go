package handlers

import (
	"time"

	"github.com/depixel/auth-service/internal/db"
	"github.com/depixel/auth-service/internal/models"
	"github.com/depixel/auth-service/internal/services"

	"github.com/gofiber/fiber/v2"
)

func ForgotPassword(c *fiber.Ctx) error {
	type Req struct {
		Email string `json:"email"`
	}
	var body Req
	if err := c.BodyParser(&body); err != nil {
		return c.Status(400).SendString("Invalid request")
	}

	var user models.User
	if err := db.DB.Where("email = ?", body.Email).First(&user).Error; err != nil {
		return c.Status(404).SendString("User not found")
	}

	token, err := services.GenerateVerificationToken()
	if err != nil {
		return c.Status(500).SendString("Failed to generate reset token")
	}
	user.ResetToken = token
	user.ResetTokenExp = time.Now().Add(30 * time.Minute)

	db.DB.Save(&user)
	services.SendResetPasswordEmail(user.Email, token)
	return c.SendString("Password reset link sent to email")
}

func ResetPassword(c *fiber.Ctx) error {
	type Req struct {
		Token       string `json:"token"`
		NewPassword string `json:"new_password"`
	}
	var body Req
	if err := c.BodyParser(&body); err != nil {
		return c.Status(400).SendString("Invalid request")
	}

	var user models.User
	if err := db.DB.Where("reset_token = ?", body.Token).First(&user).Error; err != nil {
		return c.Status(400).SendString("Invalid or expired token")
	}

	if time.Now().After(user.ResetTokenExp) {
		return c.Status(400).SendString("Token has expired")
	}

	hash, _ := services.HashPassword(body.NewPassword)
	user.PasswordHash = hash
	user.ResetToken = ""
	user.ResetTokenExp = time.Time{}
	db.DB.Save(&user)

	return c.SendString("Password reset successful")
}
