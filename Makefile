.PHONY: help build run migrate-up migrate-down docker-up docker-down publisher test clean

help: 
	@echo "Доступные команды:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-15s\033[0m %s\n", $$1, $$2}'

build: 
	@echo "Building..."
	go build -o bin/server cmd/server/main.go
	go build -o bin/publisher cmd/publisher/main.go
	@echo "Build complete!"

run: ## 
	@echo "🚀 Starting server..."
	go run cmd/server/main.go

docker-up: 
	@echo "Starting Docker containers..."
	docker-compose up -d
	@echo "Waiting for services to be ready..."
	@sleep 5
	@echo "Docker containers started!"

docker-down: 
	@echo "topping Docker containers..."
	docker-compose down
	@echo "Docker containers stopped!"

docker-logs: 
	docker-compose logs -f

migrate-up: 
	@echo "Applying database migrations..."
	PGPASSWORD=wbpass psql -h localhost -U wbuser -d wborders -f migrations/001_init.sql
	@echo "Migrations applied!"

migrate-down:
	@echo "Rolling back migrations..."
	PGPASSWORD=wbpass psql -h localhost -U wbuser -d wborders -c "DROP TABLE IF EXISTS items, payment, delivery, orders CASCADE;"
	@echo "Migrations rolled back!"

publisher:
	@echo "Publishing test order..."
	go run cmd/publisher/main.go -file=model.json -count=1

publisher-stress: 
	@echo "Publishing 1000 orders..."
	go run cmd/publisher/main.go -file=model.json -count=1000

test: 
	@echo "Running tests..."
	go test -v -race -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Tests complete! Coverage report: coverage.html"

bench: 
	@echo "Running benchmarks..."
	go test -bench=. -benchmem ./...

lint: 
	@echo "Linting code..."
	golangci-lint run ./...

install-deps:
	@echo "nstalling dependencies..."
	go mod download
	go mod tidy
	@echo "Dependencies installed!"

clean: 
	@echo "Cleaning..."
	rm -rf bin/
	rm -f coverage.out coverage.html
	@echo "Clean complete!"

full-setup: docker-up migrate-up build 
	@echo "Full setup complete!"
	@echo "Next steps:"
	@echo "  1. Run 'make run' to start the server"
	@echo "  2. Run 'make publisher' to publish a test order"
	@echo "  3. Open http://localhost:8080 in your browser"

status:
	@echo "Service Status:"
	@echo ""
	@echo "PostgreSQL:"
	@docker ps --filter "name=wb_l0_postgres" --format "table {{.Names}}\t{{.Status}}\t{{.Ports}}"
	@echo ""
	@echo "NATS Streaming:"
	@docker ps --filter "name=wb_l0_nats" --format "table {{.Names}}\t{{.Status}}\t{{.Ports}}"