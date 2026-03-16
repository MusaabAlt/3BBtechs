package handler

import (
	"go-admin/internal/service"
	"go-admin/internal/util"
	"go-admin/internal/viewmodel"

	"github.com/gofiber/fiber/v3"
)

type AuthController struct {
	authService *service.AuthService
}

func NewAuthController(authService *service.AuthService) *AuthController {
	return &AuthController{authService: authService}
}

func (h *AuthController) Register(c fiber.Ctx) error {
	var req viewmodel.RegisterRequest
	if err := c.Bind().JSON(&req); err != nil {
		return util.ValidationErrorResponse(c, "Invalid body")
	}
	response, err := h.authService.Register(&req)
	if err != nil {
		return util.ErrorResponse(c, 400, err.Error())
	}
	return util.SuccessResponse(c, response, "Registered")
}

func (h *AuthController) Login(c fiber.Ctx) error {
	var req viewmodel.LoginRequest
	if err := c.Bind().JSON(&req); err != nil {
		return util.ValidationErrorResponse(c, "Invalid body")
	}
	response, err := h.authService.Login(&req)
	if err != nil {
		return util.ErrorResponse(c, 401, err.Error())
	}
	return util.SuccessResponse(c, response, "Logged in")
}
