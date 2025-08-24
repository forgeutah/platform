.PHONY: help auth-server test-tui deps test clean docker-build docker-run

# Default target
help:
	@echo "Available targets:"
	@echo "  deps          - Download Go dependencies"
	@echo "  auth-server   - Run the authentication server"
	@echo "  test-tui      - Run the test TUI client"
	@echo "  test          - Run all tests"
	@echo "  clean         - Clean build artifacts"
	@echo "  docker-build  - Build Docker image for auth server"
	@echo "  docker-run    - Run auth server in Docker"

# Download dependencies
deps:
	go mod download
	go mod tidy

# Run the authentication server locally
auth-server:
	@echo "🚀 Starting authentication server on port 8011..."
	PORT=8011 go run cmd/auth-server/main.go

# Run the test TUI client
test-tui:
	@echo "🖥️  Starting test TUI client..."
	go run cmd/test-tui/main.go

# Run tests
test:
	go test -v ./...

# Clean build artifacts
clean:
	go clean
	rm -f forge-auth-server
	rm -f forge-test-tui

# Build binaries
build-auth-server:
	go build -o forge-auth-server cmd/auth-server/main.go

build-test-tui:
	go build -o forge-test-tui cmd/test-tui/main.go

build: build-auth-server build-test-tui

# Docker targets
docker-build:
	docker build -t forge-auth-server:latest -f Dockerfile.auth .

docker-run:
	docker run -p 3000:3000 --env-file .env forge-auth-server:latest

# Development setup
dev-setup:
	cp .env.example .env
	@echo "✅ Created .env file from template"
	@echo "📝 Please edit .env with your Slack OAuth credentials"

# Format code
fmt:
	go fmt ./...
	gofmt -w -s .

# Lint code
lint:
	golangci-lint run

# Run auth server with hot reload (requires air)
dev-auth:
	air -c .air.auth.toml

# Run test TUI with hot reload (requires air)
dev-tui:
	air -c .air.tui.toml