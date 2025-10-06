package handlers

import (
	"strings"

	"github.com/depixel/auth-service/internal/db"
	"github.com/depixel/auth-service/internal/models"
	"github.com/depixel/auth-service/internal/services"

	"github.com/gofiber/fiber/v2"
)

type AuthRequest struct {
	FirstName   string `json:"first_name"`
	LastName    string `json:"last_name"`
	Email       string `json:"email"`
	Password    string `json:"password"`
	CountryCode string `json:"country_code"`
	PhoneNumber string `json:"phone_number"`
}

type RefreshRequest struct {
	RefreshToken string `json:"refresh_token"`
}

// POST /auth/register
func Register(c *fiber.Ctx) error {
	var body AuthRequest
	if err := c.BodyParser(&body); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	// Check if email already exists
	var existing models.User
	if err := db.DB.Where("email = ?", body.Email).First(&existing).Error; err == nil {
		return c.Status(fiber.StatusConflict).JSON(fiber.Map{
			"error": "Email already in use",
		})
	}

	// Check if phone number already exists
	if err := db.DB.Where("phone_number = ?", body.PhoneNumber).First(&existing).Error; err == nil {
		return c.Status(fiber.StatusConflict).JSON(fiber.Map{
			"error": "Phone number already in use",
		})
	}

	hashed, err := services.HashPassword(body.Password)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to hash password",
		})
	}

	token, err := services.GenerateVerificationToken()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to generate verification token",
		})
	}

	user := models.User{
		FirstName:         body.FirstName,
		LastName:          body.LastName,
		Email:             body.Email,
		PasswordHash:      hashed,
		CountryCode:       body.CountryCode,
		PhoneNumber:       body.PhoneNumber,
		VerificationToken: token,
		IsEmailVerified:   false,
	}

	if err := db.DB.Create(&user).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to create user",
		})
	}

	services.SendVerificationEmail(user.Email, token)

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "Registered. Check your email to verify.",
	})
}

// POST /auth/store-user-data
func StoreUserData(c *fiber.Ctx) error {
	var body models.UserData
	if err := c.BodyParser(&body); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	// Optionally, validate UserID exists
	var user models.User
	if err := db.DB.First(&user, body.UserID).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "User not found",
		})
	}

	// Save user data
	if err := db.DB.Create(&body).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to store user data",
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "User data stored successfully",
	})
}

// POST /auth/resend-verification
func ResendVerification(c *fiber.Ctx) error {
	type Request struct {
		Email string `json:"email"`
	}

	var body Request
	if err := c.BodyParser(&body); err != nil || body.Email == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	var user models.User
	if err := db.DB.Where("email = ?", body.Email).First(&user).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "User not found",
		})
	}

	if user.IsEmailVerified {
		return c.Status(fiber.StatusConflict).JSON(fiber.Map{
			"error": "Email already verified",
		})
	}

	// Generate a new token
	token, err := services.GenerateVerificationToken()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to generate token",
		})
	}

	// Update user with new token
	user.VerificationToken = token
	if err := db.DB.Save(&user).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to update verification token",
		})
	}

	services.SendVerificationEmail(user.Email, token)

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "Verification email resent",
	})
}

// POST /auth/login
func Login(c *fiber.Ctx) error {
	type Req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	var body Req
	if err := c.BodyParser(&body); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	var user models.User
	if err := db.DB.Where("email = ?", body.Email).First(&user).Error; err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Invalid credentials",
		})
	}

	if !services.CheckPassword(body.Password, user.PasswordHash) {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Invalid credentials",
		})
	}

	if !user.IsEmailVerified {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"error": "Please verify your email first",
		})
	}

	// Generate new tokens
	accessToken, refreshToken, err := services.GenerateTokens(user.ID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Token generation failed",
		})
	}

	// Remove existing refresh sessions for the user
	if err := db.DB.Where("user_id = ?", user.ID).Delete(&models.RefreshSession{}).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to clear previous sessions",
		})
	}

	// Save the new refresh session
	session := models.RefreshSession{
		UserID:       user.ID,
		RefreshToken: refreshToken,
		UserAgent:    c.Get("User-Agent"),
		IPAddress:    c.IP(),
	}
	if err := db.DB.Create(&session).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to save session",
		})
	}
	services.LogAction(&user.ID, "LOGIN", c.IP(), c.Get("User-Agent"))
	return c.JSON(fiber.Map{
		"access_token":  accessToken,
		"refresh_token": refreshToken,
	})
}

// GET /auth/verify-email
func VerifyEmail(c *fiber.Ctx) error {
	token := c.Query("token")
	var user models.User
	if err := db.DB.Where("verification_token = ?", token).First(&user).Error; err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid or expired token",
		})
	}

	user.IsEmailVerified = true
	user.VerificationToken = ""
	if err := db.DB.Save(&user).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to update user",
		})
	}

	return c.JSON(fiber.Map{
		"message": "Email verified successfully.",
	})
}

// GET /auth/me
func Me(c *fiber.Ctx) error {
	userID := c.Locals("userID").(uint)
	// get user details from DB
	var user models.User
	if err := db.DB.Where("id = ?", userID).First(&user).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to retrieve user",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"user_id":    userID,
		"first_name": user.FirstName,
		"last_name":  user.LastName,
	})
}

// POST /auth/refresh
func RefreshToken(c *fiber.Ctx) error {
	type Req struct {
		RefreshToken string `json:"refresh_token"`
	}

	var body Req
	if err := c.BodyParser(&body); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request",
		})
	}

	// 1. Validate refresh token structure & expiration
	claims, err := services.ValidateRefreshToken(body.RefreshToken)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Invalid or expired refresh token",
		})
	}

	// 2. Check if token exists in DB for this user
	var session models.RefreshSession
	if err := db.DB.Where("user_id = ? AND refresh_token = ?", claims.UserID, body.RefreshToken).First(&session).Error; err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Session not found or token revoked",
		})
	}

	// 3. Generate new tokens
	newAccess, newRefresh, err := services.GenerateTokens(claims.UserID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to generate tokens",
		})
	}

	// 4. Update the session with new refresh token
	session.RefreshToken = newRefresh
	if err := db.DB.Save(&session).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to update session",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"access_token":  newAccess,
		"refresh_token": newRefresh,
	})
}

// POST /auth/logout
func Logout(c *fiber.Ctx) error {
	type Req struct {
		RefreshToken string `json:"refresh_token"`
	}

	var body Req
	if err := c.BodyParser(&body); err != nil || body.RefreshToken == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request. Refresh token required",
		})
	}

	userID, ok := c.Locals("userID").(uint)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Unauthorized",
		})
	}

	// Find the session tied to the refresh token and user
	var session models.RefreshSession
	err := db.DB.Where("user_id = ? AND refresh_token = ?", userID, body.RefreshToken).First(&session).Error
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Refresh token not found or already invalidated",
		})
	}

	// Delete the session
	if err := db.DB.Delete(&session).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to logout session",
		})
	}
	token := strings.TrimPrefix(c.Get("Authorization"), "Bearer ")
	claims, _ := services.ValidateAccessToken(token)

	db.DB.Create(&models.BlacklistedToken{
		Token:     token,
		ExpiresAt: claims.ExpiresAt.Time,
	})
	services.LogAction(&userID, "LOGOUT", c.IP(), c.Get("User-Agent"))
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "Logged out successfully",
	})
}

func LogoutAll(c *fiber.Ctx) error {
	userID := c.Locals("userID").(uint)
	db.DB.Where("user_id = ?", userID).Delete(&models.RefreshSession{})
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "Logged out from all sessions",
	})
}

// internal/handlers/auth.go

func ChangePassword(c *fiber.Ctx) error {
	type Req struct {
		CurrentPassword string `json:"current_password"`
		NewPassword     string `json:"new_password"`
	}

	var body Req
	if err := c.BodyParser(&body); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	userID := c.Locals("userID").(uint)

	var user models.User
	if err := db.DB.First(&user, userID).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "User not found",
		})
	}

	if !services.CheckPassword(body.CurrentPassword, user.PasswordHash) {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Current password is incorrect",
		})
	}

	hashed, err := services.HashPassword(body.NewPassword)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to hash new password",
		})
	}

	user.PasswordHash = hashed
	if err := db.DB.Save(&user).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to update password",
		})
	}
	services.LogAction(&userID, "PASSWORD_CHANGE", c.IP(), c.Get("User-Agent"))
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "Password changed successfully",
	})
}
