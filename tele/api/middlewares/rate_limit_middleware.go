package middlewares

import (
    "time"
    
    "github.com/gofiber/fiber/v2"
    "github.com/gofiber/fiber/v2/middleware/limiter"
)

func RateLimitMiddleware(max int, duration time.Duration) fiber.Handler {
    return limiter.New(limiter.Config{
        Max:               max,
        Expiration:        duration,
        LimiterMiddleware: limiter.SlidingWindow{},
        KeyGenerator: func(c *fiber.Ctx) string {
            return c.IP()
        },
        LimitReached: func(c *fiber.Ctx) error {
            return c.Status(429).JSON(fiber.Map{
                "error": "Too many requests, please try again later",
            })
        },
    })
}

func AuthRateLimitMiddleware() fiber.Handler {
    return RateLimitMiddleware(5, time.Minute) // 5 requests per minute
}

func DefaultRateLimitMiddleware() fiber.Handler {
    return RateLimitMiddleware(100, time.Minute) // 100 requests per minute
}