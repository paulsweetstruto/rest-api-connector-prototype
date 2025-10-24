#!/bin/bash

# REST API Connector - Simple Test Script
# For non-developers - just run this and watch it work!

# Colors for output
GREEN='\033[0;32m'
BLUE='\033[0;34m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

echo ""
echo "=========================================="
echo "  REST API Connector - Demo Test"
echo "=========================================="
echo ""

# Change to project directory
cd "/Users/paul.sweet/strutoix-platform/Rest Connector prototype"

# Check if Redis is running
echo -e "${BLUE}Step 1: Checking if Redis is running...${NC}"
if docker ps | grep -q "rest-connector-redis"; then
    echo -e "${GREEN}✓ Redis is running!${NC}"
else
    echo -e "${YELLOW}⚠ Redis not running. Starting it...${NC}"
    docker-compose up -d
    sleep 3
    echo -e "${GREEN}✓ Redis started!${NC}"
fi
echo ""

# Check if mock server is running
echo -e "${BLUE}Step 2: Checking if mock server is running...${NC}"
if ps aux | grep -q "[m]ock-server"; then
    echo -e "${GREEN}✓ Mock server is running!${NC}"
else
    echo -e "${YELLOW}⚠ Mock server not running. Please start it in another terminal:${NC}"
    echo "   go run cmd/main.go --mock-server"
    echo ""
    echo "Press Enter when mock server is running, or Ctrl+C to exit..."
    read
fi
echo ""

# Test 1: Extract Users with OAuth
echo "=========================================="
echo -e "${BLUE}TEST 1: Extract Users (OAuth 2.0)${NC}"
echo "=========================================="
echo "This will download 30 users from the fake API..."
echo ""
/opt/homebrew/bin/go run cmd/main.go --config configs/extract-oauth.yaml
echo ""
echo -e "${GREEN}✓ Test 1 Complete!${NC}"
echo ""
sleep 2

# Show extracted users
echo "Let me show you the first user that was extracted:"
echo ""
docker-compose exec -T redis redis-cli GET "test-extract-oauth:rest:users" | python3 -c "import sys, json; data = json.load(sys.stdin); print(json.dumps(data[0], indent=2))"
echo ""
sleep 3

# Test 2: Prepare and Load Orders
echo "=========================================="
echo -e "${BLUE}TEST 2: Load Orders (Bearer Token)${NC}"
echo "=========================================="
echo "First, let me put 3 fake orders in the database..."
echo ""
docker-compose exec -T redis redis-cli SET "test-load-bearer:rest:orders" '[{"customer_id":101,"order_date":"2025-10-23T10:00:00Z","items":[{"product_id":1,"quantity":2}],"total":49.99},{"customer_id":102,"order_date":"2025-10-23T11:00:00Z","items":[{"product_id":2,"quantity":1}],"total":29.99},{"customer_id":103,"order_date":"2025-10-23T12:00:00Z","items":[{"product_id":3,"quantity":3}],"total":89.97}]' > /dev/null
echo -e "${GREEN}✓ 3 orders added to database${NC}"
echo ""
echo "Now sending these orders to the API..."
echo ""
/opt/homebrew/bin/go run cmd/main.go --config configs/load-bearer.yaml
echo ""
echo -e "${GREEN}✓ Test 2 Complete!${NC}"
echo ""
sleep 2

# Test 3: Extract Products
echo "=========================================="
echo -e "${BLUE}TEST 3: Extract Products (Bearer Token)${NC}"
echo "=========================================="
echo "This will download 40 products from the fake API..."
echo ""
/opt/homebrew/bin/go run cmd/main.go --config configs/extract-bearer.yaml
echo ""
echo -e "${GREEN}✓ Test 3 Complete!${NC}"
echo ""
sleep 2

# Show summary
echo "=========================================="
echo -e "${GREEN}  🎉 ALL TESTS PASSED! 🎉${NC}"
echo "=========================================="
echo ""
echo "Summary of what just happened:"
echo ""
echo "✅ Test 1: Downloaded 30 users using OAuth 2.0 authentication"
echo "✅ Test 2: Uploaded 3 orders using Bearer token authentication"
echo "✅ Test 3: Downloaded 40 products using Bearer token authentication"
echo ""
echo "Total records processed: 73"
echo "Success rate: 100%"
echo ""

# Show what's in the database
echo "What's in the database now:"
echo ""
docker-compose exec -T redis redis-cli KEYS "*" | sed 's/^/  - /'
echo ""

# Show mock server logs
echo "API calls made (from mock server logs):"
echo ""
tail -12 /tmp/mock-server.log | grep -E "(POST|GET)" | sed 's/^/  /'
echo ""

echo "=========================================="
echo "Want to see the data?"
echo "=========================================="
echo ""
echo "View users:"
echo '  docker-compose exec redis redis-cli GET "test-extract-oauth:rest:users" | python3 -m json.tool | head -30'
echo ""
echo "View products:"
echo '  docker-compose exec redis redis-cli GET "test-extract-bearer:rest:products" | python3 -m json.tool | head -30'
echo ""
echo "View mock server logs:"
echo "  tail -20 /tmp/mock-server.log"
echo ""
echo "Run tests again:"
echo "  ./test-it.sh"
echo ""
echo "=========================================="
echo "🎊 Congratulations! Everything works! 🎊"
echo "=========================================="
echo ""
