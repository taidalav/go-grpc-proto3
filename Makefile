# gRPC POC Makefile
# This file provides convenient commands for building and running the gRPC application

.PHONY: all deps gen-proto server client docker-up docker-down docker-logs clean

all: gen-proto server client

# ==============================================================================
# Local Development (Go)
# ==============================================================================

# Install Go dependencies
deps:
	@echo "Installing dependencies..."
	go mod download
	go mod tidy

# Generate Go code from .proto files
gen-proto: deps
	@echo "Generating protobuf code..."
	protoc --go_out=. --go-grpc_out=. proto/hello.proto
	@echo "Protobuf code generated successfully!"

# Run the gRPC server
server: gen-proto
	@echo "Starting gRPC server on port 50051..."
	go run server/main.go

# Run the gRPC client
client: gen-proto
	@echo "Running gRPC client..."
	go run client/main.go

# ==============================================================================
# Docker Development
# ==============================================================================

# Start the application with Docker Compose
docker-up:
	@echo "Starting gRPC application with Docker Compose..."
	docker compose up -d --build

# Stop the application
docker-down:
	@echo "Stopping gRPC application..."
	docker compose down

# Stop and remove volumes
docker-down-volumes:
	@echo "Stopping and removing volumes..."
	docker compose down -v

# View logs
docker-logs:
	docker compose logs -f

# View server logs only
docker-logs-server:
	docker compose logs -f grpc-server

# Run client only (after server is ready)
docker-run-client:
	docker compose up --abort-on-container-exit grpc-client

# ==============================================================================
# Cleanup
# ==============================================================================

# Clean generated files
clean:
	@echo "Cleaning..."
	rm -f proto/*.pb.go
	go clean -cache
	@echo "Cleaned successfully!"

# Full clean
full-clean: clean
	@echo "Full clean completed!"
