package controllers

import (
    "tele/internal/models"
    "tele/internal/services"
    
    "github.com/gofiber/fiber/v2"
    "github.com/go-playground/validator/v10"
)

type AuthController struct {
    authService *services.AuthService
    validator   *validator.Validate
}

func NewAuthController(authService *services.AuthService) *AuthController {
    return &AuthController{
        authService: authService,
        validator:   validator.New(),
    }
}

// Register godoc
// @Summary Register a new user
// @Description Register a new user with email and password
// @Tags auth
// @Accept json
// @Produce json
// @Param request body models.RegisterRequest true "Register request"
// @Success 201 {object} models.AuthResponse
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /auth/register [post]
func (c *AuthController) Register(ctx *fiber.Ctx) error {
    var req models.RegisterRequest
    if err := ctx.BodyParser(&req); err != nil {
        return ctx.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
    }

    if err := c.validator.Struct(&req); err != nil {
        return ctx.Status(400).JSON(fiber.Map{"error": err.Error()})
    }

    response, err := c.authService.Register(req)
    if err != nil {
        return ctx.Status(500).JSON(fiber.Map{"error": err.Error()})
    }

    return ctx.Status(201).JSON(response)
}

// Login godoc
// @Summary Login user
// @Description Authenticate user and return JWT tokens
// @Tags auth
// @Accept json
// @Produce json
// @Param request body models.LoginRequest true "Login request"
// @Success 200 {object} models.AuthResponse
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Router /auth/login [post]
func (c *AuthController) Login(ctx *fiber.Ctx) error {
    var req models.LoginRequest
    if err := ctx.BodyParser(&req); err != nil {
        return ctx.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
    }

    if err := c.validator.Struct(&req); err != nil {
        return ctx.Status(400).JSON(fiber.Map{"error": err.Error()})
    }

    response, err := c.authService.Login(req)
    if err != nil {
        return ctx.Status(401).JSON(fiber.Map{"error": err.Error()})
    }

    return ctx.JSON(response)
}

// RefreshToken godoc
// @Summary Refresh access token
// @Description Get new access token using refresh token
// @Tags auth
// @Accept json
// @Produce json
// @Param request body models.RefreshRequest true "Refresh token request"
// @Success 200 {object} models.TokenResponse
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Router /auth/refresh [post]
func (c *AuthController) RefreshToken(ctx *fiber.Ctx) error {
    var req models.RefreshRequest
    if err := ctx.BodyParser(&req); err != nil {
        return ctx.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
    }

    if err := c.validator.Struct(&req); err != nil {
        return ctx.Status(400).JSON(fiber.Map{"error": err.Error()})
    }

    response, err := c.authService.RefreshToken(req)
    if err != nil {
        return ctx.Status(401).JSON(fiber.Map{"error": err.Error()})
    }

    return ctx.JSON(response)
}