package middlewares

import (
    "log"
    "runtime/debug"
    
    "github.com/gofiber/fiber/v2"
    "github.com/google/uuid"
)

func RecoveryMiddleware() fiber.Handler {
    return func(c *fiber.Ctx) error {
        defer func() {
            if r := recover(); r != nil {
                errorID := uuid.New().String()
                
                log.Printf("PANIC [%s]: %v\n%s", errorID, r, debug.Stack())
                
                c.Status(500).JSON(fiber.Map{
                    "error":    "Internal server error",
                    "error_id": errorID,
                })
            }
        }()
        
        return c.Next()
    }
}