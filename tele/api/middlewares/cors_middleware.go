package middlewares

import (
    "github.com/gofiber/fiber/v2"
    "github.com/gofiber/fiber/v2/middleware/cors"
)

func CORSMiddleware() fiber.Handler {
    return cors.New(cors.Config{
        AllowOrigins:     "http://localhost:3000,https://yourdomain.com",
        AllowMethods:     "GET,POST,PUT,DELETE,OPTIONS",
        AllowHeaders:     "Origin,Content-Type,Accept,Authorization,X-Request-ID",
        AllowCredentials: true,
        ExposeHeaders:    "X-Request-ID",
        MaxAge:           86400, // 24 hrs
    })
}