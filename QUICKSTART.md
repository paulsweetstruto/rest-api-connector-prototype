# Quick Start Guide

Get the REST API Connector prototype running in 5 minutes.

## Prerequisites Check

```bash
# Check Go installation
go version
# Should show: go version go1.24 or higher

# Check Docker installation
docker --version
docker-compose --version
```

## Step-by-Step Setup

### 1. Install Dependencies (30 seconds)

```bash
cd "/Users/paul.sweet/strutoix-platform/Rest Connector prototype"
go mod download
```

### 2. Start Redis (30 seconds)

```bash
# Start Redis container
docker-compose up -d

# Wait for Redis to be ready
sleep 2

# Test connection
docker-compose exec redis redis-cli ping
# Should respond: PONG
```

### 3. Start Mock API Server (Keep this running)

**Open Terminal 1:**

```bash
go run cmd/main.go --mock-server --verbose
```

You should see:
```
Mock API server starting on :8080
```

Keep this terminal window open!

### 4. Test Extract Operation with OAuth 2.0

**Open Terminal 2:**

```bash
go run cmd/main.go --config configs/extract-oauth.yaml --verbose
```

**Expected output:**
```
Loading configuration from: configs/extract-oauth.yaml
Job ID: test-extract-oauth
Operation: extract
Starting extract operation with 1 extractor(s)
Running extractor: users
Page 1: extracted 10 records (total: 10)
Page 2: extracted 10 records (total: 20)
Page 3: extracted 10 records (total: 30)
Stored 30 total records in Redis key: test-extract-oauth:rest:users
✓ Operation completed successfully
```

**View the extracted data:**

```bash
docker-compose exec redis redis-cli GET "test-extract-oauth:rest:users" | jq . | head -20
```

### 5. Test Load Operation with Bearer Token

**Still in Terminal 2:**

```bash
# First, seed test order data
docker-compose exec redis redis-cli SET "test-load-bearer:rest:orders" '[{"customer_id":101,"order_date":"2025-10-23T10:00:00Z","items":[{"product_id":1,"quantity":2}],"total":49.99},{"customer_id":102,"order_date":"2025-10-23T11:00:00Z","items":[{"product_id":2,"quantity":1}],"total":29.99}]'

# Run load operation
go run cmd/main.go --config configs/load-bearer.yaml --verbose
```

**Expected output:**
```
Loading configuration from: configs/load-bearer.yaml
Job ID: test-load-bearer
Operation: load
Reading source data from Redis key: test-load-bearer:rest:orders
Loaded 2 records from Redis
Load completed: 2 success, 0 errors
✓ Operation completed successfully
```

## Using Makefile (Easier!)

If you have `make` installed:

```bash
# Terminal 1: Start everything
make redis-up
make run-mock

# Terminal 2: Run tests
make run-extract-oauth
make view-users

make run-load
```

## What You Just Did

✅ **OAuth 2.0 Authentication:** The connector acquired an access token automatically
✅ **Pagination:** Extracted 3 pages of users (30 total records)
✅ **Redis Storage:** Stored extracted data in Redis
✅ **Template Interpolation:** Transformed Redis data into API requests
✅ **Bearer Token Auth:** Used bearer token for load operation
✅ **Error Tracking:** Configured error handling (no errors in this test)

## Next Steps

### Try Different Scenarios

**Extract products with bearer token:**
```bash
go run cmd/main.go --config configs/extract-bearer.yaml --verbose
docker-compose exec redis redis-cli GET "test-extract-bearer:rest:products" | jq .
```

**Inspect Redis keys:**
```bash
docker-compose exec redis redis-cli KEYS "*"
```

**View mock server logs:**
Check Terminal 1 to see all API requests being made

### Modify Configurations

Edit the YAML files in `configs/` to try:
- Different pagination limits
- More or fewer pages (`max_pages`)
- Custom headers
- Different authentication methods

### Clean Up

```bash
# Stop Redis
docker-compose down

# Stop mock server: Ctrl+C in Terminal 1

# Clean everything
make clean
```

## Troubleshooting

### "command not found: go"

Install Go 1.24: https://go.dev/doc/install

### "Cannot connect to Docker daemon"

Start Docker Desktop or install Docker: https://docs.docker.com/get-docker/

### "connection refused" errors

Make sure:
1. Redis is running: `docker-compose ps`
2. Mock server is running in Terminal 1
3. URLs in configs point to `http://localhost:8080`

### "key not found" errors

You need to seed data before running load operations:
```bash
make seed-orders
```

## Success Criteria

You should have:
- ✅ Redis running in Docker
- ✅ Mock API server responding on port 8080
- ✅ Successfully extracted 30 users with OAuth 2.0
- ✅ Successfully loaded 2 orders with bearer token
- ✅ Data visible in Redis using `redis-cli`

## Resources

- **Full Documentation:** See [README.md](README.md)
- **PRD Specification:** See [rest-connector.html](../rest-connector.html)
- **Configuration Examples:** Check `configs/` directory
- **Available Commands:** Run `make help`

Congratulations! Your REST API Connector prototype is working. 🎉
