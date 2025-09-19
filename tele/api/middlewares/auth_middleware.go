package middlewares

import (
    "strings"
    
    "tele/internal/services"
    
    "github.com/gofiber/fiber/v2"
)

func AuthMiddleware(authService *services.AuthService) fiber.Handler {
    return func(c *fiber.Ctx) error {
        auth := c.Get("Authorization")
        if auth == "" {
            return c.Status(401).JSON(fiber.Map{"error": "Missing authorization header"})
        }

        parts := strings.Split(auth, " ")
        if len(parts) != 2 || parts[0] != "Bearer" {
            return c.Status(401).JSON(fiber.Map{"error": "Invalid authorization format"})
        }

        token := parts[1]

        claims, err := authService.ValidateToken(token)
        if err != nil {
            return c.Status(401).JSON(fiber.Map{"error": "Invalid token"})
        }

        user, err := authService.GetUserByID(claims.UserID)
        if err != nil {
            return c.Status(401).JSON(fiber.Map{"error": "User not found"})
        }

        c.Locals("user", user)

        return c.Next()
    }
}