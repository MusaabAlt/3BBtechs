package router

import (
	"go-admin/internal/config"
	"go-admin/internal/handler"
	"go-admin/internal/service"

	"github.com/gofiber/fiber/v3"
)

func SetupRoutes(app *fiber.App) {
	db := config.GetDB()
	authService := service.NewAuthService(db)
	authController := handler.NewAuthController(authService)

	postService := service.NewPostService(db)
	postController := handler.NewPostController(postService)

	api := app.Group("/api/v1")
	auth := api.Group("/auth")
	auth.Post("/register", authController.Register)
	auth.Post("/login", authController.Login)
	posts := api.Group("/posts")
	posts.Post("", postController.CreatePost)
	posts.Get("", postController.ListPublishedPosts)
	posts.Get("/:slug", postController.GetPostBySlug)
}
