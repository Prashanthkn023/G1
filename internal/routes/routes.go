package routes

import (
	"github.com/gofiber/fiber/v2"

	"userapi/internal/handler"
	"userapi/internal/middleware"
)

func SetupRoutes(app *fiber.App, userHandler *handler.UserHandler) {
	// Add middleware
	app.Use(middleware.RequestLogger())

	// User routes
	users := app.Group("/users")
	users.Post("/", userHandler.CreateUser)
	users.Get("/", userHandler.ListUsers)
	users.Get("/:id", userHandler.GetUser)
	users.Put("/:id", userHandler.UpdateUser)
	users.Delete("/:id", userHandler.DeleteUser)
}