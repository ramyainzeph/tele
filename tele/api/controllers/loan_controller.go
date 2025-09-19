package controllers

import (
    "tele/internal/models"
    "tele/internal/services"
    
    "github.com/gofiber/fiber/v2"
    "github.com/google/uuid"
    "github.com/go-playground/validator/v10"
)

type LoanController struct {
    loanService *services.LoanService
    validator   *validator.Validate
}

func NewLoanController(loanService *services.LoanService) *LoanController {
    return &LoanController{
        loanService: loanService,
        validator:   validator.New(),
    }
}

// CreateOrUpdateLoanApplication godoc
// @Summary Create or update loan application
// @Description Create new loan application if ID is missing, update existing if ID is provided
// @Tags loan-applications
// @Accept json
// @Produce json
// @Param request body models.LoanApplicationRequest true "Loan application request"
// @Success 200 {object} models.LoanApplication "Updated application"
// @Success 201 {object} models.LoanApplication "Created application"
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Security BearerAuth
// @Router /applications [post]
func (c *LoanController) CreateOrUpdateLoanApplication(ctx *fiber.Ctx) error {
    var req models.LoanApplicationRequest
    if err := ctx.BodyParser(&req); err != nil {
        return ctx.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
    }

    if err := c.validator.Struct(&req); err != nil {
        return ctx.Status(400).JSON(fiber.Map{"error": err.Error()})
    }

    user := ctx.Locals("user").(*models.User)

    loanApp, err := c.loanService.CreateOrUpdateLoanApplication(req, user.ID)
    if err != nil {
        return ctx.Status(500).JSON(fiber.Map{"error": err.Error()})
    }

    status := 200
    if req.ID == nil {
        status = 201
    }

    return ctx.Status(status).JSON(loanApp)
}

// GetLoanApplication godoc
// @Summary Get loan application by ID
// @Description Get loan application details by ID
// @Tags loan-applications
// @Produce json
// @Param id path string true "Loan Application ID"
// @Success 200 {object} models.LoanApplication
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Security BearerAuth
// @Router /applications/{id} [get]
func (c *LoanController) GetLoanApplication(ctx *fiber.Ctx) error {
    id, err := uuid.Parse(ctx.Params("id"))
    if err != nil {
        return ctx.Status(400).JSON(fiber.Map{"error": "Invalid application ID"})
    }

    loanApp, err := c.loanService.GetLoanApplicationByID(id)
    if err != nil {
        return ctx.Status(404).JSON(fiber.Map{"error": "Loan application not found"})
    }

    return ctx.JSON(loanApp)
}

// GetAllLoanApplications godoc
// @Summary Get all loan applications
// @Description Get list of all loan applications
// @Tags loan-applications
// @Produce json
// @Success 200 {array} models.LoanApplication
// @Failure 500 {object} map[string]string
// @Security BearerAuth
// @Router /applications [get]
func (c *LoanController) GetAllLoanApplications(ctx *fiber.Ctx) error {
    loanApps, err := c.loanService.GetAllLoanApplications()
    if err != nil {
        return ctx.Status(500).JSON(fiber.Map{"error": err.Error()})
    }

    return ctx.JSON(loanApps)
}

// UpdateApplicationStatus godoc
// @Summary Update loan application status
// @Description Update the status of a loan application
// @Tags loan-applications
// @Accept json
// @Produce json
// @Param id path string true "Loan Application ID"
// @Param request body map[string]string true "Status update request"
// @Success 200 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Security BearerAuth
// @Router /applications/{id}/status [put]
func (c *LoanController) UpdateApplicationStatus(ctx *fiber.Ctx) error {
    id, err := uuid.Parse(ctx.Params("id"))
    if err != nil {
        return ctx.Status(400).JSON(fiber.Map{"error": "Invalid application ID"})
    }

    var req struct {
        Status string `json:"status" validate:"required"`
        Reason string `json:"reason"`
    }

    if err := ctx.BodyParser(&req); err != nil {
        return ctx.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
    }

    if err := c.validator.Struct(&req); err != nil {
        return ctx.Status(400).JSON(fiber.Map{"error": err.Error()})
    }

    user := ctx.Locals("user").(*models.User)

    if err := c.loanService.UpdateApplicationStatus(id, req.Status, req.Reason, user.ID); err != nil {
        return ctx.Status(404).JSON(fiber.Map{"error": "Loan application not found"})
    }

    return ctx.JSON(fiber.Map{"message": "Status updated successfully"})
}