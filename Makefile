.PHONY: build build-docker test clean push push-latest help

BINARY_NAME=create-pr-plugin
DOCKER_IMAGE=himanshu6956/create-pr-plugin
DOCKER_TAG=latest
VERSION?=v1.0.0

help: ## Show this help
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Available targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-15s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

build: ## Build binary locally
	@echo "Building binary..."
	@CGO_ENABLED=0 go build -o $(BINARY_NAME) ./cmd/plugin
	@echo "✅ Binary built: $(BINARY_NAME)"

test: ## Run tests
	@echo "Running tests..."
	@go test -v ./...
	@echo "✅ Tests passed"

build-docker: ## Build Docker image
	@echo "Building Docker image..."
	@docker build -t $(DOCKER_IMAGE):$(DOCKER_TAG) .
	@echo "✅ Docker image built: $(DOCKER_IMAGE):$(DOCKER_TAG)"

build-docker-version: ## Build Docker image with version tag
	@echo "Building Docker image with version $(VERSION)..."
	@docker build -t $(DOCKER_IMAGE):$(VERSION) -t $(DOCKER_IMAGE):latest .
	@echo "✅ Docker image built: $(DOCKER_IMAGE):$(VERSION) and $(DOCKER_IMAGE):latest"

push: ## Push Docker image to Docker Hub (version tag)
	@echo "Pushing $(DOCKER_IMAGE):$(VERSION) to Docker Hub..."
	@docker push $(DOCKER_IMAGE):$(VERSION)
	@echo "✅ Pushed $(DOCKER_IMAGE):$(VERSION)"

push-latest: ## Push Docker image to Docker Hub (latest tag)
	@echo "Pushing $(DOCKER_IMAGE):latest to Docker Hub..."
	@docker push $(DOCKER_IMAGE):latest
	@echo "✅ Pushed $(DOCKER_IMAGE):latest"

push-all: build-docker-version push push-latest ## Build and push both version and latest tags
	@echo "✅ All images pushed"

clean: ## Clean build artifacts
	@rm -f $(BINARY_NAME)
	@echo "✅ Cleaned"

docker-multiarch: ## Build multi-architecture Docker image (amd64, arm64)
	@echo "Building multi-arch image..."
	@docker buildx build --platform linux/amd64,linux/arm64 \
		-t $(DOCKER_IMAGE):$(VERSION) \
		-t $(DOCKER_IMAGE):latest \
		--push .
	@echo "✅ Multi-arch image built and pushed"

run-local: build ## Build and run locally for testing
	@echo "Running plugin locally (dry-run)..."
	@cd /tmp && mkdir -p test-plugin && cd test-plugin && \
		git init && \
		echo "test" > test.txt && \
		PLUGIN_DEBUG=true PLUGIN_DRY_RUN=true ./$(BINARY_NAME)
