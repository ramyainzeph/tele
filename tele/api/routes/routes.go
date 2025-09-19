package routes

import (
	"tele/api/controllers"
	"tele/api/middlewares"
	"tele/internal/services"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/swagger"
	"gorm.io/gorm"
)

func SetupRoutes(app *fiber.App, db *gorm.DB) {
    authService := services.NewAuthService(db)
    customerService := services.NewCustomerService(db)
    loanService := services.NewLoanService(db)
    callLogService := services.NewCallLogService(db)
    bankStatementService := services.NewBankStatementService(db)

    authController := controllers.NewAuthController(authService)
    customerController := controllers.NewCustomerController(customerService)
    loanController := controllers.NewLoanController(loanService)
    callLogController := controllers.NewCallLogController(callLogService)
    bankStatementController := controllers.NewBankStatementController(bankStatementService)

    app.Use(middlewares.RequestIDMiddleware())
    app.Use(middlewares.LoggingMiddleware())
    app.Use(middlewares.RecoveryMiddleware())
    app.Use(middlewares.CORSMiddleware())
    app.Use(middlewares.DefaultRateLimitMiddleware())
    app.Use(middlewares.AuditMiddleware())

    app.Get("/swagger/*", swagger.HandlerDefault)
    app.Get("/docs/*", swagger.New(swagger.Config{
        URL:         "http://localhost:8080/swagger/doc.json",
        DeepLinking: false,
    }))

    app.Get("/health", func(c *fiber.Ctx) error {
        return c.JSON(fiber.Map{"status": "ok", "timestamp": "now"})
    })

    app.Get("/ready", func(c *fiber.Ctx) error {
        sqlDB, err := db.DB()
        if err != nil {
            return c.Status(503).JSON(fiber.Map{"status": "not ready", "error": "database connection failed"})
        }
        
        if err := sqlDB.Ping(); err != nil {
            return c.Status(503).JSON(fiber.Map{"status": "not ready", "error": "database ping failed"})
        }
        
        return c.JSON(fiber.Map{"status": "ready"})
    })

    api := app.Group("/api/v1")

    auth := api.Group("/auth")
    auth.Use(middlewares.AuthRateLimitMiddleware()) 
    auth.Post("/register", authController.Register)
    auth.Post("/login", authController.Login)
    auth.Post("/refresh", authController.RefreshToken)

    protected := api.Group("/")
    protected.Use(middlewares.AuthMiddleware(authService))

    customers := protected.Group("/customers")
    customers.Post("/", middlewares.RequireAnyRole("admin", "loan_officer"), customerController.CreateCustomer)
    customers.Get("/", middlewares.RequireAnyRole("admin", "loan_officer", "customer_service"), customerController.GetAllCustomers)
    customers.Get("/:id", customerController.GetCustomer)
    customers.Put("/:id", middlewares.RequireAnyRole("admin", "loan_officer"), customerController.UpdateCustomer)
    customers.Delete("/:id", middlewares.RequireRole("admin"), customerController.DeleteCustomer)

    customers.Get("/:id/call-logs", callLogController.GetCallLogsByCustomer)
    customers.Get("/:id/bank-statements", bankStatementController.GetBankStatementsByCustomer)

    applications := protected.Group("/applications")
    applications.Use(middlewares.TransactionMiddleware(db)) 
    applications.Post("/", middlewares.RequireAnyRole("admin", "loan_officer"), loanController.CreateOrUpdateLoanApplication)
    applications.Get("/", middlewares.RequireAnyRole("admin", "loan_officer", "customer_service"), loanController.GetAllLoanApplications)
    applications.Get("/:id", loanController.GetLoanApplication)
    applications.Put("/:id/status", middlewares.RequireAnyRole("admin", "loan_officer"), loanController.UpdateApplicationStatus)

    callLogs := protected.Group("/call-logs")
    callLogs.Post("/", callLogController.CreateCallLog)
    callLogs.Get("/:id", callLogController.GetCallLog)

    bankStatements := protected.Group("/bank-statements")
    bankStatements.Post("/", middlewares.RequireAnyRole("admin", "loan_officer"), bankStatementController.CreateBankStatement)
    bankStatements.Get("/:id", bankStatementController.GetBankStatement)
    bankStatements.Put("/:id", middlewares.RequireAnyRole("admin", "loan_officer"), bankStatementController.UpdateBankStatement)
    bankStatements.Delete("/:id", middlewares.RequireRole("admin"), bankStatementController.DeleteBankStatement)
}