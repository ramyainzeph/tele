package controllers

import (
    "tele/internal/models"
    "tele/internal/services"
    
    "github.com/gofiber/fiber/v2"
    "github.com/google/uuid"
    "github.com/go-playground/validator/v10"
)

type BankStatementController struct {
    bankStatementService *services.BankStatementService
    validator            *validator.Validate
}

func NewBankStatementController(bankStatementService *services.BankStatementService) *BankStatementController {
    return &BankStatementController{
        bankStatementService: bankStatementService,
        validator:            validator.New(),
    }
}

// CreateBankStatement godoc
// @Summary Create a bank statement
// @Description Create a new bank statement for a customer
// @Tags bank-statements
// @Accept json
// @Produce json
// @Param request body models.BankStatementRequest true "Bank statement request"
// @Success 201 {object} models.BankStatement
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Security BearerAuth
// @Router /bank-statements [post]
func (c *BankStatementController) CreateBankStatement(ctx *fiber.Ctx) error {
    var req models.BankStatementRequest
    if err := ctx.BodyParser(&req); err != nil {
        return ctx.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
    }

    if err := c.validator.Struct(&req); err != nil {
        return ctx.Status(400).JSON(fiber.Map{"error": err.Error()})
    }

    bankStatement, err := c.bankStatementService.CreateBankStatement(req)
    if err != nil {
        return ctx.Status(500).JSON(fiber.Map{"error": err.Error()})
    }

    return ctx.Status(201).JSON(bankStatement)
}

// GetBankStatementsByCustomer godoc
// @Summary Get bank statements by customer ID
// @Description Get all bank statements for a specific customer
// @Tags bank-statements
// @Produce json
// @Param id path string true "Customer ID"
// @Success 200 {array} models.BankStatement
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Security BearerAuth
// @Router /customers/{id}/bank-statements [get]
func (c *BankStatementController) GetBankStatementsByCustomer(ctx *fiber.Ctx) error {
    customerID, err := uuid.Parse(ctx.Params("id"))
    if err != nil {
        return ctx.Status(400).JSON(fiber.Map{"error": "Invalid customer ID"})
    }

    bankStatements, err := c.bankStatementService.GetBankStatementsByCustomer(customerID)
    if err != nil {
        return ctx.Status(500).JSON(fiber.Map{"error": err.Error()})
    }

    return ctx.JSON(bankStatements)
}

// GetBankStatement godoc
// @Summary Get bank statement by ID
// @Description Get bank statement details by ID
// @Tags bank-statements
// @Produce json
// @Param id path string true "Bank Statement ID"
// @Success 200 {object} models.BankStatement
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Security BearerAuth
// @Router /bank-statements/{id} [get]
func (c *BankStatementController) GetBankStatement(ctx *fiber.Ctx) error {
    id, err := uuid.Parse(ctx.Params("id"))
    if err != nil {
        return ctx.Status(400).JSON(fiber.Map{"error": "Invalid bank statement ID"})
    }

    bankStatement, err := c.bankStatementService.GetBankStatementByID(id)
    if err != nil {
        return ctx.Status(404).JSON(fiber.Map{"error": "Bank statement not found"})
    }

    return ctx.JSON(bankStatement)
}

// UpdateBankStatement godoc
// @Summary Update bank statement
// @Description Update bank statement information
// @Tags bank-statements
// @Accept json
// @Produce json
// @Param id path string true "Bank Statement ID"
// @Param request body models.BankStatementRequest true "Bank statement request"
// @Success 200 {object} models.BankStatement
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Security BearerAuth
// @Router /bank-statements/{id} [put]
func (c *BankStatementController) UpdateBankStatement(ctx *fiber.Ctx) error {
    id, err := uuid.Parse(ctx.Params("id"))
    if err != nil {
        return ctx.Status(400).JSON(fiber.Map{"error": "Invalid bank statement ID"})
    }

    var req models.BankStatementRequest
    if err := ctx.BodyParser(&req); err != nil {
        return ctx.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
    }

    if err := c.validator.Struct(&req); err != nil {
        return ctx.Status(400).JSON(fiber.Map{"error": err.Error()})
    }

    bankStatement, err := c.bankStatementService.UpdateBankStatement(id, req)
    if err != nil {
        return ctx.Status(404).JSON(fiber.Map{"error": "Bank statement not found"})
    }

    return ctx.JSON(bankStatement)
}

// DeleteBankStatement godoc
// @Summary Delete bank statement
// @Description Delete bank statement by ID
// @Tags bank-statements
// @Param id path string true "Bank Statement ID"
// @Success 204
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Security BearerAuth
// @Router /bank-statements/{id} [delete]
func (c *BankStatementController) DeleteBankStatement(ctx *fiber.Ctx) error {
    id, err := uuid.Parse(ctx.Params("id"))
    if err != nil {
        return ctx.Status(400).JSON(fiber.Map{"error": "Invalid bank statement ID"})
    }

    if err := c.bankStatementService.DeleteBankStatement(id); err != nil {
        return ctx.Status(404).JSON(fiber.Map{"error": "Bank statement not found"})
    }

    return ctx.SendStatus(204)
}