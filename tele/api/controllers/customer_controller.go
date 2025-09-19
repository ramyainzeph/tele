package controllers

import (
    "tele/internal/models"
    "tele/internal/services"
    
    "github.com/gofiber/fiber/v2"
    "github.com/google/uuid"
    "github.com/go-playground/validator/v10"
)

type CustomerController struct {
    customerService *services.CustomerService
    validator       *validator.Validate
}

func NewCustomerController(customerService *services.CustomerService) *CustomerController {
    return &CustomerController{
        customerService: customerService,
        validator:       validator.New(),
    }
}

// CreateCustomer godoc
// @Summary Create a new customer
// @Description Create a new customer in the system
// @Tags customers
// @Accept json
// @Produce json
// @Param request body models.CustomerRequest true "Customer request"
// @Success 201 {object} models.Customer
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Security BearerAuth
// @Router /customers [post]
func (c *CustomerController) CreateCustomer(ctx *fiber.Ctx) error {
    var req models.CustomerRequest
    if err := ctx.BodyParser(&req); err != nil {
        return ctx.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
    }

    if err := c.validator.Struct(&req); err != nil {
        return ctx.Status(400).JSON(fiber.Map{"error": err.Error()})
    }

    customer, err := c.customerService.CreateCustomer(req)
    if err != nil {
        return ctx.Status(500).JSON(fiber.Map{"error": err.Error()})
    }

    return ctx.Status(201).JSON(customer)
}

// GetCustomer godoc
// @Summary Get customer by ID
// @Description Get customer details by ID
// @Tags customers
// @Produce json
// @Param id path string true "Customer ID"
// @Success 200 {object} models.Customer
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Security BearerAuth
// @Router /customers/{id} [get]
func (c *CustomerController) GetCustomer(ctx *fiber.Ctx) error {
    id, err := uuid.Parse(ctx.Params("id"))
    if err != nil {
        return ctx.Status(400).JSON(fiber.Map{"error": "Invalid customer ID"})
    }

    customer, err := c.customerService.GetCustomerByID(id)
    if err != nil {
        return ctx.Status(404).JSON(fiber.Map{"error": "Customer not found"})
    }

    return ctx.JSON(customer)
}

// GetAllCustomers godoc
// @Summary Get all customers
// @Description Get list of all customers
// @Tags customers
// @Produce json
// @Success 200 {array} models.Customer
// @Failure 500 {object} map[string]string
// @Security BearerAuth
// @Router /customers [get]
func (c *CustomerController) GetAllCustomers(ctx *fiber.Ctx) error {
    customers, err := c.customerService.GetAllCustomers()
    if err != nil {
        return ctx.Status(500).JSON(fiber.Map{"error": err.Error()})
    }

    return ctx.JSON(customers)
}

// UpdateCustomer godoc
// @Summary Update customer
// @Description Update customer information
// @Tags customers
// @Accept json
// @Produce json
// @Param id path string true "Customer ID"
// @Param request body models.CustomerRequest true "Customer request"
// @Success 200 {object} models.Customer
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Security BearerAuth
// @Router /customers/{id} [put]
func (c *CustomerController) UpdateCustomer(ctx *fiber.Ctx) error {
    id, err := uuid.Parse(ctx.Params("id"))
    if err != nil {
        return ctx.Status(400).JSON(fiber.Map{"error": "Invalid customer ID"})
    }

    var req models.CustomerRequest
    if err := ctx.BodyParser(&req); err != nil {
        return ctx.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
    }

    if err := c.validator.Struct(&req); err != nil {
        return ctx.Status(400).JSON(fiber.Map{"error": err.Error()})
    }

    customer, err := c.customerService.UpdateCustomer(id, req)
    if err != nil {
        return ctx.Status(404).JSON(fiber.Map{"error": "Customer not found"})
    }

    return ctx.JSON(customer)
}

// DeleteCustomer godoc
// @Summary Delete customer
// @Description Delete customer by ID
// @Tags customers
// @Param id path string true "Customer ID"
// @Success 204
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Security BearerAuth
// @Router /customers/{id} [delete]
func (c *CustomerController) DeleteCustomer(ctx *fiber.Ctx) error {
    id, err := uuid.Parse(ctx.Params("id"))
    if err != nil {
        return ctx.Status(400).JSON(fiber.Map{"error": "Invalid customer ID"})
    }

    if err := c.customerService.DeleteCustomer(id); err != nil {
        return ctx.Status(404).JSON(fiber.Map{"error": "Customer not found"})
    }

    return ctx.SendStatus(204)
}