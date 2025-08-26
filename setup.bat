@echo off
REM Go Boilerplate Setup Script for Windows
REM This script helps you get started quickly with the boilerplate

echo 🚀 Setting up Go Boilerplate...
echo ================================

REM Check if Go is installed
go version >nul 2>&1
if %errorlevel% neq 0 (
    echo ❌ Go is not installed. Please install Go 1.25 or higher first.
    echo    Visit: https://golang.org/dl/
    pause
    exit /b 1
)

REM Get Go version
for /f "tokens=3" %%i in ('go version') do set GO_VERSION=%%i
echo ✅ Go version: %GO_VERSION%

REM Check if .env file exists
if not exist .env (
    echo 📝 Creating .env file from template...
    if exist env.example (
        copy env.example .env >nul
        echo ✅ .env file created from env.example
        echo ⚠️  Please edit .env file with your database credentials
    ) else (
        echo ⚠️  env.example not found. Please create .env file manually
    )
) else (
    echo ✅ .env file already exists
)

REM Install dependencies
echo 📦 Installing Go dependencies...
go mod tidy
echo ✅ Dependencies installed

REM Check if PostgreSQL is running (basic check)
echo ⚠️  Please ensure PostgreSQL is running and accessible
echo    You can use Docker: docker-compose up -d

echo.
echo 🎉 Setup complete! Next steps:
echo ================================
echo 1. Edit .env file with your database credentials
echo 2. Ensure PostgreSQL is running
echo 3. Run: go run cmd/go-boilerplate/main.go
echo 4. Test: curl http://localhost:8080/health
echo.
echo 📚 Check README.md for detailed instructions
echo 🐳 Or use Docker: docker-compose up -d
echo.
pause
