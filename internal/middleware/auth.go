package middleware

import (
	"strings"

	"github.com/depixel/auth-service/internal/db"
	"github.com/depixel/auth-service/internal/models"
	"github.com/depixel/auth-service/internal/services"
	"github.com/gofiber/fiber/v2"
)

// AuthRequired ensures that the user is authenticated via JWT
func AuthRequired(c *fiber.Ctx) error {
	authHeader := c.Get("Authorization")
	if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Missing or invalid Authorization header",
		})
	}

	token := strings.TrimPrefix(authHeader, "Bearer ")

	// Validate the token
	claims, err := services.ValidateAccessToken(token)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Invalid or expired token",
		})
	}

	// Check if token is blacklisted
	var blacklisted models.BlacklistedToken
	if err := db.DB.Where("token = ?", token).First(&blacklisted).Error; err == nil {
		// Token is blacklisted
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Token has been revoked",
		})
	}

	// Save user ID into Fiber's context
	c.Locals("userID", claims.UserID)

	return c.Next()
}
