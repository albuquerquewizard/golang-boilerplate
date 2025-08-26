package main

import (
	"os"
	"os/signal"
	"syscall"

	"go-boilerplate/internal/app"
	"go-boilerplate/internal/config"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

// main is the entry point of the application
// This function sets up the server, loads configuration, and handles graceful shutdown
func main() {
	// Load configuration from environment variables and .env files
	cfg := config.LoadConfig()

	// Setup structured logging with zerolog
	// This provides better log formatting and levels
	zerolog.TimeFieldFormat = zerolog.TimeFormatUnix
	logger := log.Output(zerolog.ConsoleWriter{Out: os.Stderr})

	// Set log level based on configuration (debug, info, warn, error)
	level, err := zerolog.ParseLevel(cfg.Log.Level)
	if err != nil {
		level = zerolog.InfoLevel
	}
	zerolog.SetGlobalLevel(level)

	// Log startup information
	logger.Info().Msgf("🚀 Starting %s in %s mode", cfg.App.Name, cfg.App.Env)
	logger.Info().Msgf("📡 Server will be available at http://localhost:%s", cfg.App.Port)

	// Create and initialize the application with all dependencies
	application := app.NewApp(cfg, logger)

	// Start the HTTP server in a separate goroutine (non-blocking)
	go func() {
		if err := application.Start(); err != nil {
			logger.Fatal().Err(err).Msg("Failed to start server")
		}
	}()

	// Wait for interrupt signal (Ctrl+C) to gracefully shutdown the server
	// This ensures the server shuts down cleanly
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info().Msg("🛑 Shutting down server...")

	// Gracefully shutdown the server and close database connections
	if err := application.Shutdown(); err != nil {
		logger.Error().Err(err).Msg("Error during server shutdown")
	}

	logger.Info().Msg("✅ Server stopped")
}
