#!/bin/bash

# Setup script for the AI Learning Agent development environment

set -e

echo "🚀 Setting up AI Learning Agent development environment..."

# Check if Docker is installed
if ! command -v docker &> /dev/null; then
    echo "❌ Docker is required but not installed. Please install Docker first."
    exit 1
fi

# Check if Docker Compose is installed
if ! command -v docker-compose &> /dev/null; then
    echo "❌ Docker Compose is required but not installed. Please install Docker Compose first."
    exit 1
fi

# Check if Go is installed
if ! command -v go &> /dev/null; then
    echo "❌ Go is required but not installed. Please install Go 1.21+ first."
    exit 1
fi

# Create necessary directories
echo "📁 Creating data directories..."
mkdir -p data/vector_index
mkdir -p docker/dynamodb

# Copy environment file if it doesn't exist
if [ ! -f .env ]; then
    echo "📄 Creating .env file from example..."
    cp .env.example .env
    echo "⚠️  Please update .env with your actual configuration values"
fi

# Start infrastructure services
echo "🐳 Starting infrastructure services..."
docker-compose up -d

# Wait for services to be ready
echo "⏳ Waiting for services to be ready..."
sleep 10

# Check if DynamoDB is ready
echo "🔍 Checking DynamoDB connection..."
if curl -s http://localhost:8000 > /dev/null; then
    echo "✅ DynamoDB Local is running"
else
    echo "❌ DynamoDB Local is not responding"
fi

# Check if Redis is ready
echo "🔍 Checking Redis connection..."
if docker exec learning-agent-redis redis-cli ping | grep -q PONG; then
    echo "✅ Redis is running"
else
    echo "❌ Redis is not responding"
fi

# Install Go dependencies
echo "📦 Installing Go dependencies..."
go mod tidy

# Create initial DynamoDB tables
echo "🗄️  Creating DynamoDB tables..."
go run scripts/create-tables.go

echo "✅ Setup complete!"
echo ""
echo "🎯 Next steps:"
echo "1. Update .env with your OpenAI API key"
echo "2. Run 'go run cmd/api/main.go' to start the API server"
echo "3. Visit http://localhost:8080/health to verify the server is running"
echo "4. Check the API documentation in docs/ for available endpoints"