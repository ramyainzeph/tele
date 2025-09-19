package middlewares

import (
    "github.com/gofiber/fiber/v2"
    "gorm.io/gorm"
)

func TransactionMiddleware(db *gorm.DB) fiber.Handler {
    return func(c *fiber.Ctx) error {
        tx := db.Begin()
        if tx.Error != nil {
            return c.Status(500).JSON(fiber.Map{
                "error": "Failed to begin transaction",
            })
        }

        c.Locals("tx", tx)

        defer func() {
            if r := recover(); r != nil {
                tx.Rollback()
                panic(r)
            }
        }()

        err := c.Next()

        if err != nil {
            tx.Rollback()
            return err
        }

        if c.Response().StatusCode() >= 200 && c.Response().StatusCode() < 300 {
            if commitErr := tx.Commit().Error; commitErr != nil {
                return c.Status(500).JSON(fiber.Map{
                    "error": "Failed to commit transaction",
                })
            }
        } else {
            tx.Rollback()
        }

        return nil
    }
}