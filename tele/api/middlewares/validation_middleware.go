package middlewares

import (
    "github.com/gofiber/fiber/v2"
    "github.com/go-playground/validator/v10"
)

var validate = validator.New()

func ValidateJSON(model interface{}) fiber.Handler {
    return func(c *fiber.Ctx) error {
        if err := c.BodyParser(model); err != nil {
            return c.Status(400).JSON(fiber.Map{
                "error": "Invalid JSON format",
            })
        }

        if err := validate.Struct(model); err != nil {
            return c.Status(400).JSON(fiber.Map{
                "error":   "Validation failed",
                "details": err.Error(),
            })
        }

        c.Locals("validated_data", model)
        return c.Next()
    }
}