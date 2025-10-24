# REST API Connector Prototype

A generic REST API connector for ETL pipelines that enables integration with any RESTful API without requiring custom connector code. Supports OAuth 2.0, bearer token authentication, and dynamic request configuration.

## Features

✅ **Multiple Authentication Methods**
- OAuth 2.0 client credentials flow with automatic token refresh
- Bearer token authentication
- HTTP Basic authentication
- No authentication (public APIs)

✅ **Extract Operations**
- Pull data from REST APIs to Redis
- JSONPath-based response parsing
- Offset-based pagination support
- Configurable request headers and query parameters

✅ **Load Operations**
- Push data from Redis to REST APIs
- Template-based request body generation
- Error tracking with continue-on-error support
- Per-record processing with detailed logging

✅ **Developer Experience**
- Mock API server for isolated testing
- Docker Compose for local Redis
- Sample configurations for common scenarios
- Makefile with helpful commands

## Prerequisites

- **Go 1.24+** - [Install Go](https://go.dev/doc/install)
- **Docker & Docker Compose** - [Install Docker](https://docs.docker.com/get-docker/)
- **Make** (optional, for using Makefile commands)

## Quick Start

### 1. Install Dependencies

```bash
cd "/Users/paul.sweet/strutoix-platform/Rest Connector prototype"
go mod download
go mod tidy
```

### 2. Start Redis

```bash
docker-compose up -d

# Verify Redis is running
docker-compose exec redis redis-cli ping
# Should respond: PONG
```

### 3. Start Mock API Server

In one terminal window:

```bash
go run cmd/main.go --mock-server --verbose
```

The mock server will start on `http://localhost:8080` with the following endpoints:

- `POST /oauth/token` - OAuth 2.0 token endpoint
- `GET /api/users` - Paginated users list (50 total users)
- `GET /api/products` - Paginated products list (100 total products)
- `POST /api/orders` - Create orders
- `GET /api/error/500` - Simulates 500 error
- `GET /api/error/401` - Simulates 401 error

### 4. Run Extract Operation (OAuth 2.0)

In another terminal window:

```bash
go run cmd/main.go --config configs/extract-oauth.yaml --verbose
```

This will:
- Authenticate with OAuth 2.0
- Extract users from the mock API (3 pages, 10 per page = 30 users)
- Store results in Redis key: `test-extract-oauth:rest:users`

**View extracted data:**

```bash
docker-compose exec redis redis-cli GET "test-extract-oauth:rest:users" | jq .
```

### 5. Run Load Operation (Bearer Token)

First, seed some test order data:

```bash
docker-compose exec redis redis-cli SET "test-load-bearer:rest:orders" '[
  {
    "customer_id": 101,
    "order_date": "2025-10-23T10:00:00Z",
    "items": [{"product_id": 1, "quantity": 2}],
    "total": 49.99
  },
  {
    "customer_id": 102,
    "order_date": "2025-10-23T11:00:00Z",
    "items": [{"product_id": 2, "quantity": 1}],
    "total": 29.99
  }
]'
```

Then run the load operation:

```bash
go run cmd/main.go --config configs/load-bearer.yaml --verbose
```

This will:
- Read order data from Redis
- Authenticate with bearer token
- POST each order to the mock API
- Track any errors in Redis

## Using Makefile Commands

For convenience, use the Makefile:

```bash
# Show all available commands
make help

# Start Redis
make redis-up

# Start mock server
make run-mock

# Run extract with OAuth (in another terminal)
make run-extract-oauth

# Run extract with Bearer token
make run-extract-bearer

# Seed test data and run load
make run-load

# View extracted users
make view-users

# View extracted products
make view-products

# View load errors
make view-errors

# Clean up everything
make clean
```

## Configuration

### Configuration File Structure

```yaml
# Operation type: "extract" or "load"
operation: "extract"

# Job ID (optional, auto-generated if not provided)
job_id: "my-job-123"

# Base URL for all API requests
base_url: "https://api.example.com"

# Authentication configuration
auth:
  type: "oauth2"  # oauth2, bearer, basic, none

  oauth2:
    client_id: "your-client-id"
    client_secret: "your-client-secret"
    token_url: "https://api.example.com/oauth/token"
    grant_type: "client_credentials"
    scope: "read write"

  bearer:
    token: "your-api-token"
    header_name: "Authorization"  # default
    header_prefix: "Bearer"       # default

  basic:
    username: "api-user"
    password: "api-password"

# Redis configuration
redis:
  addr: "localhost:6379"
  password: ""
  db: 0

# Extract operations
extractor:
  - name: "users"
    url: "/v1/users"
    method: "GET"
    headers:
      Accept: "application/json"
    query_params:
      limit: 100
    pagination:
      type: "offset"      # offset, cursor, link_header, none
      limit_param: "limit"
      offset_param: "offset"
      limit: 100
      max_pages: 10
    response:
      data_path: "data"   # JSONPath to data array
      store_key: "{{jobId}}:rest:users"

# Load operations
loader:
  - name: "create_orders"
    url: "/v1/orders"
    method: "POST"
    headers:
      Content-Type: "application/json"

    source:
      redis_key: "{{jobId}}:rest:orders"
      data_path: "$"

    body_template: |
      {
        "customer_id": {{customer_id}},
        "order_date": {{order_date}},
        "items": {{items}},
        "total": {{total}}
      }

    error_tracking:
      store_errors: true
      error_key: "{{jobId}}:rest:errors"
      continue_on_error: true
```

### Template Variables

The connector supports template interpolation in:
- Redis keys (`store_key`, `redis_key`, `error_key`)
- Request bodies (`body_template`)

**Available variables:**
- `{{jobId}}` - Current job ID
- `{{field_name}}` - Any field from the source record

**Type handling:**
- Strings: Quoted (`"value"`)
- Numbers: Unquoted (`123`, `45.99`)
- Booleans: Unquoted (`true`, `false`)
- Objects/Arrays: JSON format

## Architecture

### Project Structure

```
/Users/paul.sweet/strutoix-platform/Rest Connector prototype/
├── cmd/
│   └── main.go                  # CLI entry point
├── internal/
│   ├── connector/
│   │   ├── auth.go              # Authentication implementations
│   │   ├── config.go            # Configuration types & parsing
│   │   ├── connector.go         # Main connector logic
│   │   ├── extract.go           # Extract operations
│   │   ├── load.go              # Load operations
│   │   └── template.go          # Template interpolation
│   ├── mock/
│   │   └── server.go            # Mock API server
│   └── store/
│       └── redis.go             # Redis client wrapper
├── configs/
│   ├── extract-oauth.yaml       # OAuth extract example
│   ├── extract-bearer.yaml      # Bearer extract example
│   └── load-bearer.yaml         # Load example
├── docker-compose.yaml          # Redis container
├── go.mod                       # Go dependencies
├── Makefile                     # Helper commands
└── README.md                    # This file
```

### Data Flow

**Extract Operation:**
```
REST API → HTTP Request → JSON Response → JSONPath Parsing → Redis Storage
     ↑                                                            ↓
     └─────────────── Pagination Loop ──────────────────────────┘
```

**Load Operation:**
```
Redis Storage → Template Interpolation → HTTP Request → REST API
                                              ↓
                                         Error Tracking (optional)
```

## Testing Scenarios

### Scenario 1: OAuth 2.0 Extract with Pagination

```bash
# Terminal 1: Start mock server
make run-mock

# Terminal 2: Run extract
make run-extract-oauth

# View results
make view-users
```

**Expected:**
- OAuth token acquired automatically
- 3 pages of users extracted (30 total)
- Data stored in Redis: `test-extract-oauth:rest:users`

### Scenario 2: Bearer Token Load with Error Tracking

```bash
# Terminal 1: Mock server running
make run-mock

# Terminal 2: Seed data and load
make seed-orders
make run-load
```

**Expected:**
- 3 orders loaded successfully
- Each order POSTed individually
- Errors tracked in Redis if any fail

### Scenario 3: Extract with Bearer Token

```bash
# Terminal 1: Mock server running
make run-mock

# Terminal 2: Extract products
make run-extract-bearer

# View results
make view-products
```

**Expected:**
- Bearer token authentication used
- 2 pages of products extracted (40 total)
- Data stored in Redis: `test-extract-bearer:rest:products`

## CLI Usage

```bash
# Basic usage
go run cmd/main.go --config <config-file>

# With custom job ID
go run cmd/main.go --config <config-file> --job-id my-custom-job

# Verbose logging
go run cmd/main.go --config <config-file> --verbose

# Start mock server
go run cmd/main.go --mock-server

# Mock server on custom port
go run cmd/main.go --mock-server --mock-addr :9090
```

## Troubleshooting

### Redis Connection Failed

**Error:** `failed to connect to Redis: dial tcp [::1]:6379: connect: connection refused`

**Solution:**
```bash
# Start Redis
docker-compose up -d

# Verify it's running
docker-compose ps
```

### Mock Server Not Responding

**Error:** `request failed: Get "http://localhost:8080/api/users": dial tcp [::1]:8080: connect: connection refused`

**Solution:**
```bash
# Start mock server in a separate terminal
go run cmd/main.go --mock-server
```

### OAuth Token Acquisition Failed

**Error:** `failed to acquire OAuth2 token`

**Solution:**
- Verify mock server is running
- Check the `token_url` in your config points to the mock server
- Ensure base URL is correct (`http://localhost:8080`)

### Redis Key Not Found

**Error:** `key not found: test-job:rest:orders`

**Solution:**
```bash
# Seed test data for load operations
make seed-orders

# Or manually set data
docker-compose exec redis redis-cli SET "your-job-id:rest:orders" '[...]'
```

### Template Interpolation Error

**Error:** `template variable not found in data: customer_id`

**Solution:**
- Verify your source data in Redis contains the field
- Check field names match exactly (case-sensitive)
- Use `docker-compose exec redis redis-cli GET "key"` to inspect data

## Limitations (Current Prototype)

This is a working prototype with the following limitations:

⏸️ **Not Yet Implemented:**
- Cursor-based pagination
- Link header pagination
- Rate limiting with retry-after
- Batch operations
- Advanced retry strategies
- Response caching
- GraphQL support

✅ **Implemented:**
- OAuth 2.0 client credentials
- Bearer token authentication
- Basic authentication
- Offset-based pagination
- Extract and Load operations
- Template interpolation
- Error tracking
- Mock API server for testing

## Next Steps

To extend this prototype:

1. **Add Cursor Pagination:** Implement cursor-based pagination strategy
2. **Rate Limiting:** Add token bucket rate limiter with retry-after support
3. **Batch Operations:** Support batch endpoints for load operations
4. **Integration Testing:** Add automated tests with real API scenarios
5. **Gore Pipeline Integration:** Integrate with the full Gore ETL pipeline
6. **Monitoring:** Add metrics and observability instrumentation
7. **Security:** Implement encrypted credential storage

## Contributing

This is a prototype for the Gore ETL pipeline REST connector feature. See the PRD ([rest-connector.html](../rest-connector.html)) for complete specifications.

## License

Internal use only - strutoIX Platform
