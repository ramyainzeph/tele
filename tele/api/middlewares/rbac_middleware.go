package middlewares

import (
    "tele/internal/models"
    
    "github.com/gofiber/fiber/v2"
)

func RequireRole(role string) fiber.Handler {
    return func(c *fiber.Ctx) error {
        user := c.Locals("user").(*models.User)
        if user == nil {
            return c.Status(401).JSON(fiber.Map{"error": "Unauthorized"})
        }

        if !user.HasRole(role) {
            return c.Status(403).JSON(fiber.Map{"error": "Forbidden - insufficient permissions"})
        }

        return c.Next()
    }
}

func RequireAnyRole(roles ...string) fiber.Handler {
    return func(c *fiber.Ctx) error {
        user := c.Locals("user").(*models.User)
        if user == nil {
            return c.Status(401).JSON(fiber.Map{"error": "Unauthorized"})
        }

        for _, role := range roles {
            if user.HasRole(role) {
                return c.Next()
            }
        }

        return c.Status(403).JSON(fiber.Map{"error": "Forbidden - insufficient permissions"})
    }
}