// internal/middleware/limiter.go
package middleware


import (
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/limiter"
	"time"
)

func RateLimiter() fiber.Handler {
	return limiter.New(limiter.Config{
		Max:        5,               // max 5 requests
		Expiration: 1 * time.Minute, // per minute
		LimitReached: func(c *fiber.Ctx) error {
			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
				"error": "Too many requests. Please try again later.",
			})
		},
	})
}
