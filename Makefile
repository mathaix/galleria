.PHONY: help build run test clean migrate docker-build docker-run deploy

help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Available targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-15s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

build: ## Build the application
	go build -o bin/prompt-universe cmd/api/main.go

run: ## Run the application
	go run cmd/api/main.go

test: ## Run tests
	go test -v ./...

clean: ## Clean build artifacts
	rm -rf bin/

migrate: ## Run database migrations
	@echo "Running migrations..."
	psql $(DATABASE_URL) -f migrations/001_init_schema.sql

deps: ## Download dependencies
	go mod download
	go mod tidy

dev: ## Run in development mode with hot reload (requires air)
	air

# Docker targets
docker-build: ## Build Docker image
	docker build -t prompt-universe:latest .

docker-run: ## Run Docker container
	docker run -p 8080:8080 --env-file .env prompt-universe:latest

# Deployment targets
deploy-build: ## Build for Linux (GCP VM deployment)
	GOOS=linux GOARCH=amd64 go build -o bin/prompt-universe-linux cmd/api/main.go

deploy-vm: deploy-build ## Deploy to GCP VM
	@echo "Deploying to GCP VM..."
	gcloud compute scp bin/prompt-universe-linux $(VM_INSTANCE):~/prompt-universe
	gcloud compute ssh $(VM_INSTANCE) --command="sudo systemctl restart prompt-universe"

# Linting
lint: ## Run linter
	golangci-lint run
