package middlewares

import (
    "encoding/json"
    "log"
    "strings"
    "time"
    
    "tele/internal/models"
    
    "github.com/gofiber/fiber/v2"
)

func AuditMiddleware() fiber.Handler {
    return func(c *fiber.Ctx) error {
        var userID string
        var userEmail string
        if user, ok := c.Locals("user").(*models.User); ok {
            userID = user.ID.String()
            userEmail = user.Email
        }

        startTime := time.Now()

        err := c.Next()

        if shouldAudit(c.Method(), c.Path()) {
            auditLog := map[string]interface{}{
                "timestamp":     time.Now(),
                "user_id":       userID,
                "user_email":    userEmail,
                "method":        c.Method(),
                "path":          c.Path(),
                "status_code":   c.Response().StatusCode(),
                "ip":            c.IP(),
                "user_agent":    c.Get("User-Agent"),
                "duration_ms":   time.Since(startTime).Milliseconds(),
                "request_id":    c.Locals("requestid"),
            }

            if c.Method() == "POST" || c.Method() == "PUT" {
                auditLog["request_body"] = string(c.Body())
            }

            logJSON, _ := json.Marshal(auditLog)
            log.Printf("AUDIT: %s", logJSON)
        }

        return err
    }
}

func shouldAudit(method, path string) bool {
    if method == "POST" || method == "PUT" || method == "DELETE" {
        return true
    }

    sensitiveEndpoints := []string{
        "/auth/",
        "/applications/",
    }

    for _, endpoint := range sensitiveEndpoints {
        if strings.Contains(path, endpoint) {
            return true
        }
    }

    return false
}