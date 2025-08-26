# 🚀 Go Boilerplate

A clean, simple, and beginner-friendly Go web application boilerplate that follows best practices and is easy to customize for your projects.

## ✨ Features

- **🚀 Fast & Lightweight**: Built with Fiber web framework for high performance
- **🗄️ Database Ready**: PostgreSQL with GORM ORM and auto-migrations
- **🔧 Easy Configuration**: Environment-based configuration with sensible defaults
- **📝 Structured Logging**: Beautiful console logging with zerolog
- **🛡️ Built-in Security**: CORS, request validation, and error handling
- **🏗️ Clean Architecture**: Repository pattern with clear separation of concerns
- **🐳 Docker Ready**: Includes Docker and docker-compose setup
- **📊 Health Checks**: Built-in health monitoring endpoint

## 🏗️ Project Structure

```
├── cmd/
│   └── go-boilerplate/     # Application entry point
├── internal/                # Private application code
│   ├── app/                # Application setup and configuration
│   ├── config/             # Configuration management
│   ├── controllers/        # HTTP request handlers
│   ├── middleware/         # Custom middleware
│   ├── models/             # Database models and migrations
│   ├── repositories/       # Data access layer
│   ├── routes/             # Route definitions
│   ├── services/           # Business logic layer
│   └── utils/              # Utility functions
├── docker/                 # Docker configuration
├── go.mod                  # Go module file
└── README.md               # This file
```

## 🚀 Quick Start

### Prerequisites

- Go 1.25 or higher
- PostgreSQL database
- Docker (optional, for containerized development)

### 1. Clone and Setup

```bash
# Clone this repository
git clone <your-repo-url>
cd go-boilerplate

# Install dependencies
go mod tidy
```

### 2. Configure Environment

Create a `.env` file in the root directory:

```env
# Application
APP_NAME=my-awesome-project
APP_PORT=8080
APP_ENV=development

# Database
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=your_password
DB_NAME=my_project_db
DB_SSL_MODE=disable

# Logging
LOG_LEVEL=debug
LOG_FORMAT=console

# CORS (for frontend integration)
CORS_ALLOWED_ORIGINS=http://localhost:3000,http://localhost:8080
CORS_ALLOWED_METHODS=GET,POST,PUT,DELETE,OPTIONS
CORS_ALLOWED_HEADERS=Content-Type,Authorization
```

### 3. Run the Application

```bash
# Run directly with Go
go run cmd/go-boilerplate/main.go

# Or build and run
go build -o bin/app cmd/go-boilerplate/main.go
./bin/app
```

### 4. Test the API

```bash
# Health check
curl http://localhost:8080/health

# Should return:
# {
#   "status": "healthy",
#   "timestamp": "2024-01-01T00:00:00Z",
#   "version": "1.0.0"
# }
```

## 🐳 Docker Development

### Using Docker Compose (Recommended)

```bash
# Start PostgreSQL and the application
docker-compose up -d

# View logs
docker-compose logs -f

# Stop services
docker-compose down
```

### Manual Docker

```bash
# Build the image
docker build -t go-boilerplate .

# Run the container
docker run -p 8080:8080 --env-file .env go-boilerplate
```

## 🛠️ Customization Guide

### Adding New Models

1. **Create a new model** in `internal/models/`:

```go
// internal/models/product.go
package models

import (
    "time"
    "gorm.io/gorm"
)

type Product struct {
    ID          uint           `json:"id" gorm:"primaryKey"`
    Name        string         `json:"name" gorm:"not null"`
    Description string         `json:"description"`
    Price       float64        `json:"price" gorm:"not null"`
    CreatedAt   time.Time      `json:"created_at"`
    UpdatedAt   time.Time      `json:"updated_at"`
    DeletedAt   gorm.DeletedAt `json:"deleted_at" gorm:"index"`
}
```

2. **Add to migrations** in `internal/models/models.go`:

```go
func Models() []interface{} {
    return []interface{}{
        &User{},
        &Product{}, // Add your new model here
    }
}
```

3. **Create repository** in `internal/repositories/`:

```go
// internal/repositories/product_repository.go
package repositories

import (
    "go-boilerplate/internal/models"
    "gorm.io/gorm"
)

type ProductRepository struct {
    db *gorm.DB
}

func NewProductRepository(db *gorm.DB) *ProductRepository {
    return &ProductRepository{db: db}
}

func (r *ProductRepository) Create(product *models.Product) error {
    return r.db.Create(product).Error
}

func (r *ProductRepository) FindByID(id uint) (*models.Product, error) {
    var product models.Product
    err := r.db.First(&product, id).Error
    return &product, err
}

// Add more methods as needed...
```

4. **Create service** in `internal/services/`:

```go
// internal/services/product_service.go
package services

import (
    "go-boilerplate/internal/models"
    "go-boilerplate/internal/repositories"
)

type ProductService struct {
    productRepo *repositories.ProductRepository
}

func NewProductService(productRepo *repositories.ProductRepository) *ProductService {
    return &ProductService{productRepo: productRepo}
}

func (s *ProductService) CreateProduct(product *models.Product) error {
    return s.productRepo.Create(product)
}

func (s *ProductService) GetProduct(id uint) (*models.Product, error) {
    return s.productRepo.FindByID(id)
}
```

5. **Create controller** in `internal/controllers/`:

```go
// internal/controllers/product_controller.go
package controllers

import (
    "strconv"
    "go-boilerplate/internal/models"
    "go-boilerplate/internal/services"
    "github.com/gofiber/fiber/v2"
)

type ProductController struct {
    productService *services.ProductService
}

func NewProductController(productService *services.ProductService) *ProductController {
    return &ProductController{productService: productService}
}

func (c *ProductController) Create(ctx *fiber.Ctx) error {
    var product models.Product
    if err := ctx.BodyParser(&product); err != nil {
        return ctx.Status(400).JSON(fiber.Map{"error": err.Error()})
    }
    
    if err := c.productService.CreateProduct(&product); err != nil {
        return ctx.Status(500).JSON(fiber.Map{"error": err.Error()})
    }
    
    return ctx.Status(201).JSON(product)
}

func (c *ProductController) GetByID(ctx *fiber.Ctx) error {
    id, err := strconv.ParseUint(ctx.Params("id"), 10, 32)
    if err != nil {
        return ctx.Status(400).JSON(fiber.Map{"error": "Invalid ID"})
    }
    
    product, err := c.productService.GetProduct(uint(id))
    if err != nil {
        return ctx.Status(404).JSON(fiber.Map{"error": "Product not found"})
    }
    
    return ctx.JSON(product)
}
```

6. **Add routes** in `internal/routes/routes.go`:

```go
func SetupRoutes(app *fiber.App, ctrls *controllers.Controllers) {
    // ... existing routes ...
    
    // Product routes
    products := app.Group("/api/products")
    products.Post("/", ctrls.Product.Create)
    products.Get("/:id", ctrls.Product.GetByID)
}
```

### Adding New Middleware

Create custom middleware in `internal/middleware/`:

```go
// internal/middleware/auth.go
package middleware

import (
    "github.com/gofiber/fiber/v2"
)

func AuthMiddleware() fiber.Handler {
    return func(c *fiber.Ctx) error {
        // Your authentication logic here
        token := c.Get("Authorization")
        if token == "" {
            return c.Status(401).JSON(fiber.Map{"error": "Unauthorized"})
        }
        
        // Validate token and set user in context
        // c.Locals("user", user)
        
        return c.Next()
    }
}
```

## 🔧 Configuration Options

### Environment Variables

| Variable | Default | Description |
|----------|---------|-------------|
| `APP_NAME` | `go-boilerplate` | Application name |
| `APP_PORT` | `8080` | HTTP server port |
| `APP_ENV` | `development` | Environment (dev/staging/prod) |
| `DB_HOST` | `localhost` | Database host |
| `DB_PORT` | `5432` | Database port |
| `DB_USER` | `postgres` | Database username |
| `DB_PASSWORD` | `password` | Database password |
| `DB_NAME` | `go_boilerplate` | Database name |
| `DB_SSL_MODE` | `disable` | Database SSL mode |
| `LOG_LEVEL` | `debug` | Log level (debug/info/warn/error) |
| `LOG_FORMAT` | `console` | Log format (console/json) |

### Database Configuration

The boilerplate supports PostgreSQL by default. To use a different database:

1. Update `go.mod` with your preferred GORM driver
2. Modify `internal/config/db.go` for your database connection
3. Update environment variables accordingly

## 📚 Learning Resources

- **Go Language**: [golang.org](https://golang.org/)
- **Fiber Framework**: [gofiber.io](https://gofiber.io/)
- **GORM ORM**: [gorm.io](https://gorm.io/)
- **Go Modules**: [go.dev/blog/using-go-modules](https://go.dev/blog/using-go-modules)

## 🤝 Contributing

This is a personal boilerplate, but feel free to fork and customize it for your needs!

## 📄 License

This project is open source and available under the [MIT License](LICENSE).

## 🆘 Troubleshooting

### Common Issues

1. **Port already in use**: Change `APP_PORT` in your `.env` file
2. **Database connection failed**: Check your PostgreSQL service and credentials
3. **Import errors**: Run `go mod tidy` to clean up dependencies
4. **Permission denied**: Make sure you have write permissions in the project directory

### Getting Help

- Check the logs for detailed error messages
- Verify your environment configuration
- Ensure all dependencies are properly installed
- Check that PostgreSQL is running and accessible

---

**Happy coding! 🎉**

This boilerplate is designed to get you started quickly while teaching you Go best practices. Start simple and add features as you need them!
