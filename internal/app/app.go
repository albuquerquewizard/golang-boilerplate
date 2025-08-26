package app

import (
	"strings"
	"time"

	"go-boilerplate/internal/config"
	"go-boilerplate/internal/controllers"
	"go-boilerplate/internal/middleware"
	"go-boilerplate/internal/models"
	"go-boilerplate/internal/repositories"
	"go-boilerplate/internal/routes"
	"go-boilerplate/internal/services"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/rs/zerolog"
)

// App holds all the application dependencies and configuration
// This struct follows the dependency injection pattern for better testability
type App struct {
	FiberApp    *fiber.App                 // HTTP server instance
	Config      *config.Config             // Application configuration
	Database    *config.Database           // Database connection
	Repos       *repositories.Repositories // Data access layer
	Services    *services.Services         // Business logic layer
	Controllers *controllers.Controllers   // HTTP request handlers
}

// NewApp creates a new application instance with all dependencies initialized
// This is the main factory function that sets up the entire application
func NewApp(cfg *config.Config, logger zerolog.Logger) *App {
	// Initialize database connection
	database := config.NewDatabase(cfg)

	// Run database migrations automatically
	// This creates/updates database tables based on your Go structs
	if err := models.AutoMigrate(database.DB); err != nil {
		logger.Fatal().Err(err).Msg("Failed to run database migrations")
	}

	// Seed initial data (optional - for development/testing)
	if err := models.SeedData(database.DB); err != nil {
		logger.Warn().Err(err).Msg("Failed to seed initial data")
	}

	// Initialize repositories (data access layer)
	repos := repositories.NewRepositories(database.DB)

	// Initialize services (business logic layer)
	svcs := services.NewServices(repos)

	// Initialize controllers (HTTP handlers)
	ctrls := controllers.NewControllers(svcs)

	// Create Fiber web framework instance with custom configuration
	app := fiber.New(fiber.Config{
		ErrorHandler: middleware.GlobalErrorHandler, // Custom error handling
		ReadTimeout:  10 * time.Second,              // Request read timeout
		WriteTimeout: 10 * time.Second,              // Response write timeout
		IdleTimeout:  120 * time.Second,             // Keep-alive timeout
	})

	// Health check endpoint for monitoring (before timeout middleware)
	app.Get("/health", func(c *fiber.Ctx) error {
		// Check if database is accessible
		if err := database.HealthCheck(); err != nil {
			return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{
				"status": "unhealthy",
				"error":  "Database connection failed",
			})
		}

		return c.JSON(fiber.Map{
			"status":    "healthy",
			"timestamp": time.Now().UTC(),
			"version":   "1.0.0",
		})
	})

	// Setup all middleware (CORS, logging, panic recovery, etc.)
	setupMiddleware(app, cfg, logger)

	// Add timestamp to context for error handlers
	app.Use(func(c *fiber.Ctx) error {
		c.Locals("timestamp", time.Now().UTC().Format(time.RFC3339))
		return c.Next()
	})

	// Setup all application routes
	routes.SetupRoutes(app, ctrls)

	// Setup custom handlers for common HTTP errors
	app.Use(middleware.NotFoundHandler)         // 404 Not Found
	app.Use(middleware.MethodNotAllowedHandler) // 405 Method Not Allowed

	return &App{
		FiberApp:    app,
		Config:      cfg,
		Database:    database,
		Repos:       repos,
		Services:    svcs,
		Controllers: ctrls,
	}
}

// setupMiddleware configures all middleware for the application
// Middleware runs before your route handlers and can modify requests/responses
func setupMiddleware(app *fiber.App, cfg *config.Config, appLogger zerolog.Logger) {
	// Custom panic recovery middleware with logging
	// This prevents the server from crashing if a handler panics
	app.Use(middleware.PanicRecoveryMiddleware(appLogger))

	// CORS middleware for handling cross-origin requests
	// Useful when your frontend is on a different domain/port
	app.Use(cors.New(cors.Config{
		AllowOrigins:     strings.Join(cfg.CORS.AllowedOrigins, ","),
		AllowMethods:     strings.Join(cfg.CORS.AllowedMethods, ","),
		AllowHeaders:     strings.Join(cfg.CORS.AllowedHeaders, ","),
		AllowCredentials: true,
	}))

	// HTTP request logging middleware
	// Logs all incoming requests with status, latency, method, and path
	app.Use(logger.New(logger.Config{
		Format: "[${time}] ${status} - ${latency} ${method} ${path}\n",
	}))

	// NOTE: Timeout middleware removed from global scope
	// It will be applied only to API routes for better control
}

// Start starts the HTTP server on the configured port
func (a *App) Start() error {
	return a.FiberApp.Listen(":" + a.Config.App.Port)
}

// Shutdown gracefully shuts down the application
// This closes database connections and stops the HTTP server cleanly
func (a *App) Shutdown() error {
	if err := a.Database.Close(); err != nil {
		return err
	}
	return a.FiberApp.Shutdown()
}
