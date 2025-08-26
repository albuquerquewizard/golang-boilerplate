package models

import (
	"log"

	"go-boilerplate/internal/config"

	"gorm.io/gorm"
)

// Models returns all models for auto migration
// Add your new models here to automatically create database tables
func Models() []interface{} {
	return []interface{}{
		&User{}, // Example user model - you can modify or remove this

		// TODO: Add your project-specific models here
		// Examples for different project types:

		// For E-commerce projects:
		// &Product{},
		// &Order{},
		// &Category{},

		// For Blog projects:
		// &Post{},
		// &Comment{},
		// &Tag{},

		// For Task Management:
		// &Task{},
		// &Project{},
		// &Team{},

		// For Social Media:
		// &Profile{},
		// &Post{},
		// &Follow{},
	}
}

// AutoMigrate runs database migrations for all models
// This automatically creates/updates database tables based on your Go structs
// No need to write SQL migration files - GORM handles everything!
func AutoMigrate(db *gorm.DB) error {
	log.Println("🔄 Running database migrations...")

	if err := db.AutoMigrate(Models()...); err != nil {
		return err
	}

	log.Println("✅ Database migrations completed successfully")
	return nil
}

// SeedData seeds the database with initial data
// This is optional and mainly useful for development/testing
// You can add sample data here to get started quickly
func SeedData(db *gorm.DB) error {
	log.Println("🌱 Seeding database with initial data...")

	// Load configuration to get app information
	cfg := config.LoadConfig()
	log.Printf("📋 App: %s (%s)", cfg.App.Name, cfg.App.Env)

	// TODO: Add sample data for your specific project type
	// Examples:

	// For development/testing, you might want to add:
	// - A default admin user
	// - Sample products/categories
	// - Test data for your features

	// For production, you might want to:
	// - Add system configuration
	// - Create default roles/permissions
	// - Set up initial settings

	log.Println("✅ Database seeding completed")
	return nil
}
