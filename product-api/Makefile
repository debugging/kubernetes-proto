# Variables
APP_NAME=product-api
VERSION?=1.0.0
REGISTRY?=
IMAGE_NAME=$(if $(REGISTRY),$(REGISTRY)/$(APP_NAME),$(APP_NAME))
PORT?=8082
INVENTORY_API_URL?=http://localhost:8081

# Build the Go binary
build:
	@echo "Building $(APP_NAME)..."
	@CGO_ENABLED=0 go build -o bin/$(APP_NAME) -ldflags '-s -w' .
	@echo "Build complete: bin/$(APP_NAME)"

# Build Docker image
docker-build:
	@echo "Building Docker image $(IMAGE_NAME):$(VERSION)..."
	@podman build --platform linux/amd64 -t $(IMAGE_NAME):$(VERSION) -t $(IMAGE_NAME):latest .
	@echo "Docker image built: $(IMAGE_NAME):$(VERSION)"

# Run the application locally
run:
	@echo "Running $(APP_NAME) on port $(PORT)..."
	@PORT=$(PORT) INVENTORY_API_URL=$(INVENTORY_API_URL) go run main.go

# Run tests
test:
	@echo "Running tests..."
	@go test -v ./...

# Clean build artifacts
clean:
	@echo "Cleaning build artifacts..."
	@rm -rf bin/
	@echo "Clean complete"

# Push Docker image to registry
docker-push:
	@echo "Pushing $(IMAGE_NAME):$(VERSION) to registry..."
	@podman push $(IMAGE_NAME):$(VERSION)
	@podman push $(IMAGE_NAME):latest

.PHONY: build docker-build run test clean docker-push
