package router

import (
	"go-admin/internal/config"
	"go-admin/internal/handler"
	"go-admin/internal/middleware"
	"go-admin/internal/service"

	"github.com/gofiber/fiber/v3"
)

func SetupRoutes(app *fiber.App) {
	db := config.GetDB()
	authService := service.NewAuthService(db)
	authController := handler.NewAuthController(authService)

	api := app.Group("/api/v1")
	auth := api.Group("/auth")
	auth.Post("/register", authController.Register)
	auth.Post("/login", authController.Login)

	protected := api.Group("", middleware.AuthMiddleware)
}
