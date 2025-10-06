package main

import (
	"log"
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/joho/godotenv"

	"github.com/depixel/auth-service/internal/db"
	"github.com/depixel/auth-service/internal/handlers"
	"github.com/gofiber/fiber/v2/middleware/cors"
)

func main() {
	// Load .env file (only useful for local dev)
	if err := godotenv.Load(); err == nil {
		log.Println("✅ .env file loaded")
	} else {
		log.Println("⚠️ No .env file found, relying on environment variables")
	}

	// Critical environment variables
	required := []string{"SMTP_USER", "SMTP_PASS", "SMTP_HOST", "SMTP_PORT"}
	for _, key := range required {
		if os.Getenv(key) == "" {
			log.Fatalf("❌ Missing required env var: %s", key)
		}
	}

	// Initialize database connection
	db.Init()

	// Start Fiber app
	app := fiber.New()
	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowMethods: "*",
		AllowHeaders: "*",
	}))
	// Setup API routes
	handlers.SetupRoutes(app)

	// Port handling (Render injects PORT, fallback to 8000 locally)
	port := os.Getenv("PORT")
	if port == "" {
		port = "8000"
	}

	log.Printf("🚀 Auth Service running on port %s\n", port)
	log.Fatal(app.Listen(":" + port))
}
