#!/bin/bash

# Go Boilerplate Setup Script
# This script helps you get started quickly with the boilerplate

set -e

echo "🚀 Setting up Go Boilerplate..."
echo "================================"

# Check if Go is installed
if ! command -v go &> /dev/null; then
    echo "❌ Go is not installed. Please install Go 1.25 or higher first."
    echo "   Visit: https://golang.org/dl/"
    exit 1
fi

# Check Go version
GO_VERSION=$(go version | awk '{print $3}' | sed 's/go//')
echo "✅ Go version: $GO_VERSION"

# Check if .env file exists
if [ ! -f .env ]; then
    echo "📝 Creating .env file from template..."
    if [ -f env.example ]; then
        cp env.example .env
        echo "✅ .env file created from env.example"
        echo "⚠️  Please edit .env file with your database credentials"
    else
        echo "⚠️  env.example not found. Please create .env file manually"
    fi
else
    echo "✅ .env file already exists"
fi

# Install dependencies
echo "📦 Installing Go dependencies..."
go mod tidy
echo "✅ Dependencies installed"

# Check if PostgreSQL is running (basic check)
if command -v pg_isready &> /dev/null; then
    if pg_isready -q; then
        echo "✅ PostgreSQL is running"
    else
        echo "⚠️  PostgreSQL is not running. Please start PostgreSQL service"
    fi
else
    echo "⚠️  PostgreSQL client not found. Please ensure PostgreSQL is installed"
fi

echo ""
echo "🎉 Setup complete! Next steps:"
echo "================================"
echo "1. Edit .env file with your database credentials"
echo "2. Ensure PostgreSQL is running"
echo "3. Run: go run cmd/go-boilerplate/main.go"
echo "4. Test: curl http://localhost:8080/health"
echo ""
echo "📚 Check README.md for detailed instructions"
echo "🐳 Or use Docker: docker-compose up -d"
