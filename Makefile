.PHONY: all temporal account-agent transfer-agent router deps clean

# Start all services
all: temporal deps
	@echo "Starting all services..."
	@make -j3 account-agent transfer-agent router

# Start Temporal (docker-compose)
temporal:
	@echo "Starting Temporal..."
	docker-compose up -d

# Stop Temporal
temporal-stop:
	docker-compose down

# Install dependencies
deps: deps-go deps-python

deps-go:
	@echo "Installing Go dependencies..."
	cd account-agent && go mod tidy
	cd router && go mod tidy

deps-python:
	@echo "Installing Python dependencies..."
	cd transfer-agent && pip install -r requirements.txt -q

# Run Account Agent
account-agent:
	@echo "Starting Account Agent on :8082..."
	cd account-agent && go run .

# Run Transfer Agent
transfer-agent:
	@echo "Starting Transfer Agent on :8087..."
	cd transfer-agent && python main.py

# Run Router
router:
	@echo "Starting Router on :8081..."
	cd router && go run .

# Clean
clean:
	@echo "Cleaning up..."
	docker-compose down -v 2>/dev/null || true

# Development - run each service in separate terminal
dev-account:
	cd account-agent && go run .

dev-transfer:
	cd transfer-agent && python main.py

dev-router:
	cd router && go run .

# Help
help:
	@echo "Agentic Example - Tri-Cognitive Architecture Demo"
	@echo ""
	@echo "Usage:"
	@echo "  make temporal      - Start Temporal (requires Docker)"
	@echo "  make deps          - Install all dependencies"
	@echo "  make account-agent - Run Account Agent (Go) on :8082"
	@echo "  make transfer-agent- Run Transfer Agent (Python) on :8087"
	@echo "  make router        - Run Router (Go) on :8081"
	@echo ""
	@echo "Quick Start:"
	@echo "  1. make temporal   - Start Temporal in Docker"
	@echo "  2. make deps       - Install dependencies"
	@echo "  3. In 3 terminals:"
	@echo "     - make dev-account"
	@echo "     - make dev-transfer"
	@echo "     - make dev-router"
	@echo "  4. Open http://localhost:8081"

