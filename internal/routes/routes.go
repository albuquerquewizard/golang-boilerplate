package routes

import (
	"go-boilerplate/internal/controllers"
	"go-boilerplate/internal/utils"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/timeout"
)

// SetupRoutes configures all the routes for the application
func SetupRoutes(app *fiber.App, controllers *controllers.Controllers) {
	// Health check endpoint (NO timeout middleware - responds instantly)
	app.Get("/api/health", func(c *fiber.Ctx) error {
		return utils.SuccessResponse(c, "Welcome to Fiber API", fiber.Map{
			"status":  "success",
			"version": "1.0.0",
		})
	})

	// Create API group with timeout middleware
	// This applies 30-second timeout ONLY to API routes, not to health checks
	api := app.Group("/api", timeout.New(func(c *fiber.Ctx) error {
		return c.Status(fiber.StatusRequestTimeout).JSON(fiber.Map{
			"error": "Request timeout",
		})
	}, 30*time.Second))

	// User routes (public for practice projects)
	users := api.Group("/users")
	users.Post("/", controllers.User.CreateUser)
	users.Get("/", controllers.User.ListUsers)
	users.Get("/:id", controllers.User.GetUser)
	users.Put("/:id", controllers.User.UpdateUser)
	users.Delete("/:id", controllers.User.DeleteUser)

	// TODO: Add more API routes here
}
