#!/bin/bash

# AI Among Us - Chat E2E Run Script
# This script helps you run the application in different modes

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Function to print colored messages
print_info() {
    echo -e "${BLUE}ℹ️  $1${NC}"
}

print_success() {
    echo -e "${GREEN}✅ $1${NC}"
}

print_warning() {
    echo -e "${YELLOW}⚠️  $1${NC}"
}

print_error() {
    echo -e "${RED}❌ $1${NC}"
}

# Function to check if Docker is installed
check_docker() {
    if ! command -v docker &> /dev/null; then
        print_error "Docker is not installed. Please install Docker first."
        exit 1
    fi
    print_success "Docker is installed"
}

# Function to check if Docker Compose is installed
check_docker_compose() {
    if ! command -v docker-compose &> /dev/null && ! docker compose version &> /dev/null; then
        print_error "Docker Compose is not installed. Please install Docker Compose first."
        exit 1
    fi
    print_success "Docker Compose is installed"
}

# Function to check if Go is installed
check_go() {
    if ! command -v go &> /dev/null; then
        print_error "Go is not installed. Please install Go first."
        exit 1
    fi
    print_success "Go is installed ($(go version))"
}

# Function to check if Redis is running locally
check_redis() {
    if ! command -v redis-cli &> /dev/null; then
        print_warning "redis-cli is not installed. Cannot check Redis status."
        return 1
    fi
    
    if redis-cli ping &> /dev/null; then
        print_success "Redis is running locally"
        return 0
    else
        print_warning "Redis is not running locally"
        return 1
    fi
}

# Function to run with Docker Compose
run_docker() {
    print_info "Starting application with Docker Compose..."
    check_docker
    check_docker_compose
    
    print_info "Building and starting containers..."
    docker-compose up --build
}

# Function to run with Docker Compose in detached mode
run_docker_detached() {
    print_info "Starting application with Docker Compose (detached mode)..."
    check_docker
    check_docker_compose
    
    print_info "Building and starting containers in background..."
    docker-compose up --build -d
    
    print_success "Containers started in background"
    print_info "View logs with: docker-compose logs -f"
    print_info "Stop with: docker-compose down"
    print_info "Application running at: http://localhost:8082"
}

# Function to stop Docker containers
stop_docker() {
    print_info "Stopping Docker containers..."
    docker-compose down
    print_success "Containers stopped"
}

# Function to run locally (development mode)
run_local() {
    print_info "Starting application in local development mode..."
    check_go
    
    # Check if Redis is running
    if ! check_redis; then
        print_error "Redis is required but not running."
        print_info "Please start Redis first:"
        print_info "  - On Linux: sudo systemctl start redis"
        print_info "  - On macOS: brew services start redis"
        print_info "  - Or use Docker: docker run -d -p 6379:6379 redis:alpine"
        exit 1
    fi
    
    print_info "Installing dependencies..."
    go mod download
    
    print_info "Building application..."
    go build -o chat-fiber main.go
    
    print_success "Build complete!"
    print_info "Starting server on http://localhost:8080"
    ./chat-fiber
}

# Function to run in development mode with hot reload
run_dev() {
    print_info "Starting application in development mode with hot reload..."
    check_go
    
    # Check if Redis is running
    if ! check_redis; then
        print_error "Redis is required but not running."
        print_info "Starting Redis with Docker..."
        docker run -d --name chat-redis -p 6379:6379 redis:alpine
        sleep 2
        print_success "Redis started"
    fi
    
    # Check if air is installed (hot reload tool)
    if ! command -v air &> /dev/null; then
        print_warning "Air (hot reload tool) is not installed."
        print_info "Installing Air..."
        go install github.com/cosmtrek/air@latest
    fi
    
    print_info "Starting server with hot reload on http://localhost:8080"
    air
}

# Function to build the application
build() {
    print_info "Building application..."
    check_go
    
    go mod download
    go build -o chat-fiber main.go
    
    print_success "Build complete! Binary: ./chat-fiber"
}

# Function to clean up
clean() {
    print_info "Cleaning up..."
    
    # Remove binary
    if [ -f "chat-fiber" ]; then
        rm chat-fiber
        print_success "Removed binary: chat-fiber"
    fi
    
    # Stop and remove Docker containers
    if docker-compose ps &> /dev/null; then
        docker-compose down -v
        print_success "Removed Docker containers and volumes"
    fi
    
    print_success "Cleanup complete!"
}

# Function to show application status
status() {
    print_info "Checking application status..."
    
    echo ""
    print_info "Docker Containers:"
    if docker-compose ps 2>/dev/null; then
        docker-compose ps
    else
        print_warning "No Docker containers running"
    fi
    
    echo ""
    print_info "Local Redis:"
    if check_redis; then
        redis-cli info server | grep redis_version || true
    fi
    
    echo ""
    print_info "Local Binary:"
    if [ -f "chat-fiber" ]; then
        ls -lh chat-fiber
    else
        print_warning "Binary not found (run './run.sh build' to create)"
    fi
}

# Function to show help
show_help() {
    echo ""
    echo "AI Among Us - Chat E2E Run Script"
    echo ""
    echo "Usage: ./run.sh [command]"
    echo ""
    echo "Commands:"
    echo "  docker          - Run with Docker Compose (foreground)"
    echo "  docker-bg       - Run with Docker Compose (background/detached)"
    echo "  stop            - Stop Docker containers"
    echo "  local           - Run locally (requires Redis running)"
    echo "  dev             - Run in development mode with hot reload"
    echo "  build           - Build the application binary"
    echo "  clean           - Clean up binaries and Docker containers"
    echo "  status          - Show application status"
    echo "  help            - Show this help message"
    echo ""
    echo "Examples:"
    echo "  ./run.sh docker-bg    # Start in background with Docker"
    echo "  ./run.sh local        # Run locally for development"
    echo "  ./run.sh stop         # Stop all containers"
    echo ""
}

# Main script logic
case "${1:-help}" in
    docker)
        run_docker
        ;;
    docker-bg)
        run_docker_detached
        ;;
    stop)
        stop_docker
        ;;
    local)
        run_local
        ;;
    dev)
        run_dev
        ;;
    build)
        build
        ;;
    clean)
        clean
        ;;
    status)
        status
        ;;
    help|--help|-h)
        show_help
        ;;
    *)
        print_error "Unknown command: $1"
        show_help
        exit 1
        ;;
esac
