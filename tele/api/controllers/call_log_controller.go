package controllers

import (
    "tele/internal/models"
    "tele/internal/services"
    
    "github.com/gofiber/fiber/v2"
    "github.com/google/uuid"
    "github.com/go-playground/validator/v10"
)

type CallLogController struct {
    callLogService *services.CallLogService
    validator      *validator.Validate
}

func NewCallLogController(callLogService *services.CallLogService) *CallLogController {
    return &CallLogController{
        callLogService: callLogService,
        validator:      validator.New(),
    }
}

// CreateCallLog godoc
// @Summary Create a call log
// @Description Create a new call log for a customer
// @Tags call-logs
// @Accept json
// @Produce json
// @Param request body models.CallLogRequest true "Call log request"
// @Success 201 {object} models.CallLog
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Security BearerAuth
// @Router /call-logs [post]
func (c *CallLogController) CreateCallLog(ctx *fiber.Ctx) error {
    var req models.CallLogRequest
    if err := ctx.BodyParser(&req); err != nil {
        return ctx.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
    }

    if err := c.validator.Struct(&req); err != nil {
        return ctx.Status(400).JSON(fiber.Map{"error": err.Error()})
    }

    user := ctx.Locals("user").(*models.User)

    callLog, err := c.callLogService.CreateCallLog(req, user.ID)
    if err != nil {
        return ctx.Status(500).JSON(fiber.Map{"error": err.Error()})
    }

    return ctx.Status(201).JSON(callLog)
}

// GetCallLogsByCustomer godoc
// @Summary Get call logs by customer ID
// @Description Get all call logs for a specific customer
// @Tags call-logs
// @Produce json
// @Param id path string true "Customer ID"
// @Success 200 {array} models.CallLog
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Security BearerAuth
// @Router /customers/{id}/call-logs [get]
func (c *CallLogController) GetCallLogsByCustomer(ctx *fiber.Ctx) error {
    customerID, err := uuid.Parse(ctx.Params("id"))
    if err != nil {
        return ctx.Status(400).JSON(fiber.Map{"error": "Invalid customer ID"})
    }

    callLogs, err := c.callLogService.GetCallLogsByCustomer(customerID)
    if err != nil {
        return ctx.Status(500).JSON(fiber.Map{"error": err.Error()})
    }

    return ctx.JSON(callLogs)
}

// GetCallLog godoc
// @Summary Get call log by ID
// @Description Get call log details by ID
// @Tags call-logs
// @Produce json
// @Param id path string true "Call Log ID"
// @Success 200 {object} models.CallLog
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Security BearerAuth
// @Router /call-logs/{id} [get]
func (c *CallLogController) GetCallLog(ctx *fiber.Ctx) error {
    id, err := uuid.Parse(ctx.Params("id"))
    if err != nil {
        return ctx.Status(400).JSON(fiber.Map{"error": "Invalid call log ID"})
    }

    callLog, err := c.callLogService.GetCallLogByID(id)
    if err != nil {
        return ctx.Status(404).JSON(fiber.Map{"error": "Call log not found"})
    }

    return ctx.JSON(callLog)
}