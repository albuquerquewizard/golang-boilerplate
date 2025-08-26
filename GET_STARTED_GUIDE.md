# 🚀 **Complete Project Setup Guide**

## **How to Start a New Project Using This Boilerplate**

This guide will walk you through the complete process of setting up a new project using your Go backend boilerplate, step by step.

---

## 📋 **Prerequisites**

- Go 1.25 or higher installed
- Git installed
- Docker and Docker Compose (recommended)
- PostgreSQL (if not using Docker)
- Your favorite code editor (VS Code, Vim, etc.)

---

## 🚀 **Step-by-Step Setup Process**

### **Step 1: Clone Your Boilerplate Repository**

```bash
# Clone your boilerplate to a new project directory
git clone <your-github-repo-url> my-new-project
cd my-new-project

# Remove the existing git history to start fresh
rm -rf .git
```

### **Step 2: Initialize New Git Repository**

```bash
# Initialize new git repository
git init

# Add all files
git add .

# Make initial commit
git commit -m "Initial commit: Project setup from boilerplate"
```

### **Step 3: Update Project Configuration**

#### **A. Update go.mod**

```go
// Change the module name in go.mod
module my-new-project  // Change this to your project name

go 1.25.0
// ... rest stays the same
```

#### **B. Update internal/config/config.go**

```go
// Change default values in setDefaults() function
func setDefaults() {
    viper.SetDefault("APP_NAME", "my-new-project")  // Change this
    viper.SetDefault("DB_NAME", "my_new_project_db") // Change this
    // ... rest stays the same
}
```

#### **C. Update docker/docker-compose.yml**

```yaml
# Change container names and database name
services:
  app:
    container_name: my_new_project_app  # Change this
    environment:
      - DB_NAME=my_new_project_db       # Change this
  
  db:
    container_name: my_new_project_db   # Change this
    environment:
      POSTGRES_DB: my_new_project_db   # Change this
```

### **Step 4: Set Up Environment Configuration**

```bash
# Copy environment template
cp env.example .env

# Edit .env file with your project settings
# Use your favorite editor (VS Code, Vim, etc.)
code .env
```

**Example .env content:**

```env

# Application
APP_NAME=my-new-project
APP_PORT=8080
APP_ENV=development

# Database
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=your_secure_password
DB_NAME=my_new_project_db
DB_SSL_MODE=disable

# Logging
LOG_LEVEL=debug
LOG_FORMAT=console

# CORS
CORS_ALLOWED_ORIGINS=http://localhost:3000,http://localhost:8080
CORS_ALLOWED_METHODS=GET,POST,PUT,DELETE,OPTIONS
CORS_ALLOWED_HEADERS=Content-Type,Authorization

# Development Settings
DEBUG=true
HOT_RELOAD=true
```

### **Step 5: Install Dependencies**

```bash
# Install Go dependencies
go mod tidy

# Verify dependencies
go mod verify
```

### **Step 6: Start Database**

**Option A: Using Docker (Recommended for development)**

```bash
# Start PostgreSQL with Docker Compose
docker-compose up -d db

# Check if database is running
docker-compose ps
```

**Option B: Local PostgreSQL**

```bash
# Install PostgreSQL locally (Windows)
# Download from: https://www.postgresql.org/download/windows/

# Create database
createdb my_new_project_db
```

### **Step 7: Test Your Setup**

```bash
# Build the application
go build -o bin/app cmd/go-boilerplate/main.go

# Run the application
go run cmd/go-boilerplate/main.go
```

**Expected output:**
```

🚀 Starting my-new-project in development mode
📡 Server will be available at http://localhost:8080
✅ Database migrations completed
✅ Server started successfully
```

### **Step 8: Verify Everything Works**

Open your browser or use curl to test:

```bash
# Health check
curl http://localhost:8080/health

# API health check
curl http://localhost:8080/api/health
```

### **Step 9: Start Building Your Features**

Now you can start adding your own models, routes, and business logic!

---

## 🎯 **Quick Commands Reference**

```bash
# Development
go run cmd/go-boilerplate/main.go    # Run locally
docker-compose up -d                  # Run with Docker
docker-compose logs -f                # View logs

# Building
go build -o bin/app cmd/go-boilerplate/main.go
./bin/app

# Testing
go test ./...                         # Run tests
go mod tidy                          # Clean dependencies

# Database
docker-compose up -d db              # Start database only
docker-compose down                  # Stop all services

# Using Makefile (if available)
make run                             # Run application
make build                           # Build application
make test                            # Run tests
make docker-run                      # Run with Docker
make docker-stop                     # Stop Docker services

# Using Taskfile (if available)
task run                             # Run application
task build                           # Build application
task test                            # Run tests
task docker:compose                  # Start with Docker Compose
task docker:compose:down             # Stop Docker Compose
```
