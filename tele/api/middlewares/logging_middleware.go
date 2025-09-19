package middlewares

import (
    "time"
    
    "github.com/gofiber/fiber/v2"
    "github.com/gofiber/fiber/v2/middleware/logger"
    "github.com/google/uuid"
)

func LoggingMiddleware() fiber.Handler {
    return logger.New(logger.Config{
        Format: "[${time}] ${status} - ${latency} ${method} ${path} - ${ip} - RequestID: ${locals:requestid}\n",
        TimeFormat: time.RFC3339,
        TimeZone:   "UTC",
        Next: func(c *fiber.Ctx) bool {
            return c.Path() == "/health" || c.Path() == "/ready"
        },
        Done: func(c *fiber.Ctx, logString []byte) {
        },
    })
}

func RequestIDMiddleware() fiber.Handler {
    return func(c *fiber.Ctx) error {
        requestID := uuid.New().String()
        c.Locals("requestid", requestID)
        c.Set("X-Request-ID", requestID)
        return c.Next()
    }
}