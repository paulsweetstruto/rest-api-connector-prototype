.PHONY: help build run-mock run-extract run-load redis-up redis-down redis-cli clean deps seed-orders

help: ## Show this help message
	@echo "REST API Connector Prototype - Available Commands"
	@echo ""
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-20s\033[0m %s\n", $$1, $$2}'

deps: ## Download Go dependencies
	go mod download
	go mod tidy

build: ## Build the connector binary
	go build -o bin/rest-connector cmd/main.go

redis-up: ## Start Redis using Docker Compose
	docker-compose up -d
	@echo "Waiting for Redis to be ready..."
	@sleep 2
	@docker-compose exec -T redis redis-cli ping

redis-down: ## Stop Redis container
	docker-compose down

redis-cli: ## Open Redis CLI
	docker-compose exec redis redis-cli

run-mock: ## Start the mock API server
	go run cmd/main.go --mock-server --verbose

run-extract-oauth: redis-up ## Run OAuth extract example (requires Redis and mock server)
	@echo "Make sure mock server is running in another terminal: make run-mock"
	go run cmd/main.go --config configs/extract-oauth.yaml --verbose

run-extract-bearer: redis-up ## Run Bearer extract example (requires Redis and mock server)
	@echo "Make sure mock server is running in another terminal: make run-mock"
	go run cmd/main.go --config configs/extract-bearer.yaml --verbose

run-load: redis-up seed-orders ## Run load example (requires Redis, mock server, and seeded data)
	@echo "Make sure mock server is running in another terminal: make run-mock"
	go run cmd/main.go --config configs/load-bearer.yaml --verbose

seed-orders: redis-up ## Seed test order data into Redis for load testing
	@echo "Seeding test order data into Redis..."
	@docker-compose exec -T redis redis-cli SET "test-load-bearer:rest:orders" '[{"customer_id":101,"order_date":"2025-10-23T10:00:00Z","items":[{"product_id":1,"quantity":2}],"total":49.99},{"customer_id":102,"order_date":"2025-10-23T11:00:00Z","items":[{"product_id":2,"quantity":1}],"total":29.99},{"customer_id":103,"order_date":"2025-10-23T12:00:00Z","items":[{"product_id":3,"quantity":3}],"total":89.97}]'
	@echo "✓ Seeded 3 test orders"

view-users: ## View extracted users from Redis
	@echo "Extracted users:"
	@docker-compose exec -T redis redis-cli GET "test-extract-oauth:rest:users" | jq .

view-products: ## View extracted products from Redis
	@echo "Extracted products:"
	@docker-compose exec -T redis redis-cli GET "test-extract-bearer:rest:products" | jq .

view-errors: ## View load errors from Redis
	@echo "Load errors:"
	@docker-compose exec -T redis redis-cli GET "test-load-bearer:rest:errors" | jq .

clean: ## Clean up build artifacts and stop containers
	rm -rf bin/
	docker-compose down -v

test-flow: ## Run complete test flow (extract → load)
	@echo "Starting complete test flow..."
	@echo ""
	@echo "Step 1: Starting Redis..."
	@make redis-up
	@echo ""
	@echo "Step 2: Starting mock API server in background..."
	@go run cmd/main.go --mock-server > /tmp/mock-server.log 2>&1 &
	@echo $$! > /tmp/mock-server.pid
	@sleep 2
	@echo ""
	@echo "Step 3: Running OAuth extract..."
	@make run-extract-oauth
	@echo ""
	@echo "Step 4: Running Bearer extract..."
	@make run-extract-bearer
	@echo ""
	@echo "Step 5: Seeding order data..."
	@make seed-orders
	@echo ""
	@echo "Step 6: Running load operation..."
	@make run-load
	@echo ""
	@echo "Step 7: Viewing results..."
	@make view-users
	@echo ""
	@make view-products
	@echo ""
	@echo "Step 8: Cleaning up..."
	@kill `cat /tmp/mock-server.pid` 2>/dev/null || true
	@rm -f /tmp/mock-server.pid /tmp/mock-server.log
	@echo ""
	@echo "✓ Test flow completed successfully"
