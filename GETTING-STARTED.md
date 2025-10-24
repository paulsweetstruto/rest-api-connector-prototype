# Getting Started Checklist

Follow this checklist to get the REST API Connector prototype up and running.

## Pre-Flight Checklist

### ☐ Prerequisites Installed

- [ ] **Go 1.24+** installed and in PATH
  ```bash
  go version
  # Should show: go version go1.24.x darwin/amd64
  ```

- [ ] **Docker** installed and running
  ```bash
  docker --version
  docker ps
  ```

- [ ] **Docker Compose** installed
  ```bash
  docker-compose --version
  # OR
  docker compose version
  ```

- [ ] **Git** installed (if cloning from repo)
  ```bash
  git --version
  ```

- [ ] **(Optional) jq** for JSON viewing
  ```bash
  jq --version
  # Install with: brew install jq
  ```

### ☐ Project Setup

- [ ] Navigate to project directory
  ```bash
  cd "/Users/paul.sweet/strutoix-platform/Rest Connector prototype"
  ```

- [ ] Verify all files present
  ```bash
  ls -la
  # Should see: cmd/, internal/, configs/, go.mod, docker-compose.yaml, etc.
  ```

- [ ] Run setup verification script
  ```bash
  chmod +x verify-setup.sh
  ./verify-setup.sh
  ```

### ☐ Download Dependencies

- [ ] Download Go modules
  ```bash
  go mod download
  go mod tidy
  ```

- [ ] Verify dependencies downloaded
  ```bash
  go mod verify
  # Should output: all modules verified
  ```

### ☐ Start Infrastructure

- [ ] Start Redis container
  ```bash
  docker-compose up -d
  ```

- [ ] Verify Redis is running
  ```bash
  docker-compose ps
  # rest-connector-redis should be "Up"
  ```

- [ ] Test Redis connection
  ```bash
  docker-compose exec redis redis-cli ping
  # Should respond: PONG
  ```

## First Test - OAuth Extract

### ☐ Terminal 1: Mock API Server

- [ ] Open first terminal window
  ```bash
  cd "/Users/paul.sweet/strutoix-platform/Rest Connector prototype"
  ```

- [ ] Start mock server with verbose logging
  ```bash
  go run cmd/main.go --mock-server --verbose
  ```

- [ ] Verify server started
  ```
  Should see: Mock API server starting on :8080
  ```

- [ ] Keep this terminal open and running

### ☐ Terminal 2: Run Extract

- [ ] Open second terminal window
  ```bash
  cd "/Users/paul.sweet/strutoix-platform/Rest Connector prototype"
  ```

- [ ] Run OAuth extract operation
  ```bash
  go run cmd/main.go --config configs/extract-oauth.yaml --verbose
  ```

- [ ] Verify success message
  ```
  Should see: ✓ Operation completed successfully
  ```

- [ ] Check extracted data
  ```bash
  docker-compose exec redis redis-cli GET "test-extract-oauth:rest:users"
  ```

- [ ] View formatted data (if jq installed)
  ```bash
  docker-compose exec redis redis-cli GET "test-extract-oauth:rest:users" | jq . | head -30
  ```

### ☐ Verify Extract Results

- [ ] Confirm 30 users extracted
  ```bash
  docker-compose exec redis redis-cli GET "test-extract-oauth:rest:users" | jq '. | length'
  # Should show: 30
  ```

- [ ] Check mock server logs (Terminal 1)
  ```
  Should see OAuth token request and 3 GET /api/users requests
  ```

## Second Test - Bearer Load

### ☐ Seed Test Data

- [ ] In Terminal 2, seed order data
  ```bash
  docker-compose exec redis redis-cli SET "test-load-bearer:rest:orders" '[{"customer_id":101,"order_date":"2025-10-23T10:00:00Z","items":[{"product_id":1,"quantity":2}],"total":49.99},{"customer_id":102,"order_date":"2025-10-23T11:00:00Z","items":[{"product_id":2,"quantity":1}],"total":29.99}]'
  ```

- [ ] Verify data seeded
  ```bash
  docker-compose exec redis redis-cli GET "test-load-bearer:rest:orders" | jq '. | length'
  # Should show: 2
  ```

### ☐ Run Load Operation

- [ ] Still in Terminal 2, run load
  ```bash
  go run cmd/main.go --config configs/load-bearer.yaml --verbose
  ```

- [ ] Verify success message
  ```
  Should see: Load completed: 2 success, 0 errors
  Should see: ✓ Operation completed successfully
  ```

- [ ] Check mock server logs (Terminal 1)
  ```
  Should see 2 POST /api/orders requests
  ```

## Third Test - Bearer Extract

### ☐ Extract Products

- [ ] In Terminal 2, run bearer extract
  ```bash
  go run cmd/main.go --config configs/extract-bearer.yaml --verbose
  ```

- [ ] Verify 40 products extracted
  ```bash
  docker-compose exec redis redis-cli GET "test-extract-bearer:rest:products" | jq '. | length'
  # Should show: 40
  ```

## Using Makefile (Easier!)

### ☐ Alternative: Use Makefile Commands

If you prefer using `make` commands:

- [ ] View available commands
  ```bash
  make help
  ```

- [ ] Start Redis
  ```bash
  make redis-up
  ```

- [ ] Terminal 1: Start mock server
  ```bash
  make run-mock
  ```

- [ ] Terminal 2: Run extracts
  ```bash
  make run-extract-oauth
  make run-extract-bearer
  ```

- [ ] Run load operation
  ```bash
  make seed-orders
  make run-load
  ```

- [ ] View results
  ```bash
  make view-users
  make view-products
  ```

## Verification Checklist

### ☐ All Tests Passed

- [ ] OAuth 2.0 authentication worked
- [ ] 30 users extracted and stored in Redis
- [ ] Bearer token authentication worked
- [ ] 40 products extracted and stored in Redis
- [ ] 2 orders loaded successfully
- [ ] Mock server responded to all requests
- [ ] No errors in connector logs
- [ ] No errors in mock server logs

### ☐ Data Verification

- [ ] Check all Redis keys exist
  ```bash
  docker-compose exec redis redis-cli KEYS "*"
  # Should show 3 keys: *users, *products, *orders
  ```

- [ ] Verify data structure is correct
  ```bash
  docker-compose exec redis redis-cli GET "test-extract-oauth:rest:users" | jq '.[0]'
  # Should show a user object with id, first_name, last_name, email, created_at
  ```

## Troubleshooting

### ☐ If Something Fails

- [ ] Check Go is installed: `go version`
- [ ] Check Docker is running: `docker ps`
- [ ] Check Redis is running: `docker-compose ps`
- [ ] Check mock server is running in Terminal 1
- [ ] Verify config files exist in `configs/` directory
- [ ] Check for port conflicts (8080, 6379)
- [ ] Review error messages in logs
- [ ] Run setup verification: `./verify-setup.sh`

### ☐ Common Issues

**Problem:** `connection refused` to Redis
- **Solution:** Run `docker-compose up -d`

**Problem:** `connection refused` to mock server
- **Solution:** Ensure mock server is running in Terminal 1

**Problem:** `key not found` error for load operation
- **Solution:** Run `make seed-orders` first

**Problem:** `go: command not found`
- **Solution:** Install Go 1.24 from https://go.dev/doc/install

**Problem:** OAuth token acquisition fails
- **Solution:** Verify mock server is running and accessible at localhost:8080

## Clean Up

### ☐ When Done Testing

- [ ] Stop mock server (Ctrl+C in Terminal 1)
- [ ] Stop Redis container
  ```bash
  docker-compose down
  ```
- [ ] (Optional) Remove Redis data volume
  ```bash
  docker-compose down -v
  ```
- [ ] (Optional) Clean build artifacts
  ```bash
  make clean
  ```

## Next Steps

### ☐ Explore Further

- [ ] Read [README.md](README.md) for detailed documentation
- [ ] Review [PROJECT-SUMMARY.md](PROJECT-SUMMARY.md) for architecture details
- [ ] Examine config files in `configs/` directory
- [ ] Review code in `internal/` directory
- [ ] Try modifying configs (change pagination limits, URLs, etc.)
- [ ] Add your own mock endpoints
- [ ] Test with real APIs (carefully!)

### ☐ Customize

- [ ] Create custom config files for your use case
- [ ] Modify pagination settings
- [ ] Add custom headers
- [ ] Test different authentication methods
- [ ] Experiment with template interpolation

## Success! 🎉

If you've checked all the boxes above, you have successfully:

✅ Set up the REST API Connector prototype
✅ Started Redis and the mock API server
✅ Run OAuth 2.0 extract operation (30 users)
✅ Run bearer token extract operation (40 products)
✅ Run load operation (2 orders)
✅ Verified all data in Redis

You're now ready to:
- Customize configurations for your use cases
- Integrate with real APIs
- Extend the prototype with additional features
- Deploy to production environments (with additional hardening)

## Resources

- **Quick Start:** [QUICKSTART.md](QUICKSTART.md) - 5-minute guide
- **Full Documentation:** [README.md](README.md) - Complete reference
- **Project Summary:** [PROJECT-SUMMARY.md](PROJECT-SUMMARY.md) - Architecture overview
- **PRD Reference:** [rest-connector.html](../rest-connector.html) - Original requirements

## Getting Help

If you encounter issues:

1. Run the setup verification script: `./verify-setup.sh`
2. Check the troubleshooting section in [README.md](README.md)
3. Review mock server logs in Terminal 1
4. Examine Redis data: `docker-compose exec redis redis-cli KEYS "*"`
5. Enable verbose logging: `--verbose` flag

---

**Congratulations on getting started with the REST API Connector prototype!**
