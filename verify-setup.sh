#!/bin/bash

# REST API Connector Prototype - Setup Verification Script
# This script checks that all prerequisites are met

set -e

echo "========================================"
echo "REST API Connector - Setup Verification"
echo "========================================"
echo ""

# Color codes
GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Track overall status
ALL_GOOD=true

# Check Go installation
echo "1. Checking Go installation..."
if command -v go &> /dev/null; then
    GO_VERSION=$(go version | awk '{print $3}')
    echo -e "${GREEN}✓${NC} Go is installed: $GO_VERSION"

    # Check version is at least 1.24
    GO_MINOR=$(echo $GO_VERSION | sed 's/go1\.\([0-9]*\).*/\1/')
    if [ "$GO_MINOR" -ge 24 ]; then
        echo -e "${GREEN}✓${NC} Go version is 1.24 or higher"
    else
        echo -e "${YELLOW}⚠${NC} Go version is below 1.24. Please upgrade to Go 1.24+"
        ALL_GOOD=false
    fi
else
    echo -e "${RED}✗${NC} Go is not installed"
    echo "  Install from: https://go.dev/doc/install"
    ALL_GOOD=false
fi
echo ""

# Check Docker installation
echo "2. Checking Docker installation..."
if command -v docker &> /dev/null; then
    DOCKER_VERSION=$(docker --version)
    echo -e "${GREEN}✓${NC} Docker is installed: $DOCKER_VERSION"
else
    echo -e "${RED}✗${NC} Docker is not installed"
    echo "  Install from: https://docs.docker.com/get-docker/"
    ALL_GOOD=false
fi
echo ""

# Check Docker Compose
echo "3. Checking Docker Compose..."
if command -v docker-compose &> /dev/null; then
    COMPOSE_VERSION=$(docker-compose --version)
    echo -e "${GREEN}✓${NC} Docker Compose is installed: $COMPOSE_VERSION"
elif docker compose version &> /dev/null; then
    COMPOSE_VERSION=$(docker compose version)
    echo -e "${GREEN}✓${NC} Docker Compose (plugin) is installed: $COMPOSE_VERSION"
else
    echo -e "${RED}✗${NC} Docker Compose is not installed"
    ALL_GOOD=false
fi
echo ""

# Check project structure
echo "4. Checking project structure..."
REQUIRED_DIRS=("cmd" "internal/connector" "internal/mock" "internal/store" "configs")
for dir in "${REQUIRED_DIRS[@]}"; do
    if [ -d "$dir" ]; then
        echo -e "${GREEN}✓${NC} Directory exists: $dir"
    else
        echo -e "${RED}✗${NC} Missing directory: $dir"
        ALL_GOOD=false
    fi
done
echo ""

# Check required files
echo "5. Checking required files..."
REQUIRED_FILES=("go.mod" "docker-compose.yaml" "Makefile" "README.md")
for file in "${REQUIRED_FILES[@]}"; do
    if [ -f "$file" ]; then
        echo -e "${GREEN}✓${NC} File exists: $file"
    else
        echo -e "${RED}✗${NC} Missing file: $file"
        ALL_GOOD=false
    fi
done
echo ""

# Check config files
echo "6. Checking configuration files..."
CONFIG_FILES=("configs/extract-oauth.yaml" "configs/extract-bearer.yaml" "configs/load-bearer.yaml")
for file in "${CONFIG_FILES[@]}"; do
    if [ -f "$file" ]; then
        echo -e "${GREEN}✓${NC} Config exists: $file"
    else
        echo -e "${RED}✗${NC} Missing config: $file"
        ALL_GOOD=false
    fi
done
echo ""

# Check if Docker daemon is running
echo "7. Checking Docker daemon..."
if docker info &> /dev/null; then
    echo -e "${GREEN}✓${NC} Docker daemon is running"
else
    echo -e "${YELLOW}⚠${NC} Docker daemon is not running"
    echo "  Start Docker Desktop or run: sudo systemctl start docker"
    ALL_GOOD=false
fi
echo ""

# Try to download Go dependencies
echo "8. Checking Go dependencies..."
if command -v go &> /dev/null; then
    echo "  Downloading dependencies..."
    if go mod download &> /dev/null; then
        echo -e "${GREEN}✓${NC} Go dependencies downloaded successfully"
    else
        echo -e "${YELLOW}⚠${NC} Failed to download Go dependencies"
        echo "  Run: go mod download"
        ALL_GOOD=false
    fi
else
    echo -e "${YELLOW}⚠${NC} Skipping (Go not installed)"
fi
echo ""

# Check if Redis container exists
echo "9. Checking Redis container..."
if docker ps -a --format '{{.Names}}' | grep -q "rest-connector-redis"; then
    if docker ps --format '{{.Names}}' | grep -q "rest-connector-redis"; then
        echo -e "${GREEN}✓${NC} Redis container is running"
    else
        echo -e "${YELLOW}⚠${NC} Redis container exists but is not running"
        echo "  Start with: docker-compose up -d"
    fi
else
    echo -e "${YELLOW}⚠${NC} Redis container not created yet"
    echo "  Create with: docker-compose up -d"
fi
echo ""

# Check for jq (optional but helpful)
echo "10. Checking optional tools..."
if command -v jq &> /dev/null; then
    echo -e "${GREEN}✓${NC} jq is installed (for JSON viewing)"
else
    echo -e "${YELLOW}ℹ${NC} jq not installed (optional, helps view JSON data)"
    echo "  Install with: brew install jq (macOS) or apt-get install jq (Linux)"
fi
echo ""

# Final summary
echo "========================================"
if [ "$ALL_GOOD" = true ]; then
    echo -e "${GREEN}✓ All checks passed!${NC}"
    echo ""
    echo "You're ready to start:"
    echo "  1. Start Redis:       docker-compose up -d"
    echo "  2. Start mock server: go run cmd/main.go --mock-server"
    echo "  3. Run extract:       go run cmd/main.go --config configs/extract-oauth.yaml"
    echo ""
    echo "Or use the Makefile:"
    echo "  make redis-up"
    echo "  make run-mock"
    echo "  make run-extract-oauth"
else
    echo -e "${RED}✗ Some checks failed${NC}"
    echo ""
    echo "Please fix the issues above before proceeding."
    echo "See README.md or QUICKSTART.md for detailed setup instructions."
fi
echo "========================================"
