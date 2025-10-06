package handlers

import (
	"github.com/depixel/auth-service/internal/middleware"

	"github.com/gofiber/fiber/v2"
)

func SetupRoutes(app *fiber.App) {
	auth := app.Group("/auth")
	// Rate-limited routes
	auth.Post("/login", middleware.RateLimiter(), Login)
	auth.Post("/register", middleware.RateLimiter(), Register)
	auth.Post("/forgot-password", middleware.RateLimiter(), ForgotPassword)
	auth.Post("/resend-verification", middleware.RateLimiter(), ResendVerification)
	auth.Post("/store-user-data", middleware.RateLimiter(), StoreUserData)

	// Other routes
	auth.Get("/verify-email", VerifyEmail)
	auth.Get("/me", middleware.AuthRequired, Me)
	auth.Post("/refresh", RefreshToken)
	auth.Post("/reset-password", ResetPassword)
	auth.Post("/logout", middleware.AuthRequired, Logout)
	auth.Post("/change-password", middleware.AuthRequired, ChangePassword)

	app.Get("/audit-logs", middleware.AuthRequired, GetAuditLogs)

}
