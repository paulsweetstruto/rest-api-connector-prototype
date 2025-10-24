# Non-Technical User Guide - See It Working!

**For:** Non-developers who want to see the REST API Connector in action
**Time Required:** 5 minutes
**Difficulty:** Easy (just copy and paste commands)

---

## What You'll See

By the end of this guide, you'll see:
1. ✅ The connector extract 30 user records from a fake API
2. ✅ The data stored in a database (Redis)
3. ✅ The connector send 3 orders back to the API
4. ✅ All operations working automatically

**No coding required!** Just copy and paste the commands below.

---

## Prerequisites Check

Everything is already set up! Just verify:

```bash
# Check if Redis is running (you should see "rest-connector-redis")
docker ps
```

**Expected:** You should see a container named `rest-connector-redis` with status "Up"

```bash
# Check if mock server is running
ps aux | grep "mock-server" | grep -v grep
```

**Expected:** You should see a process running `go run cmd/main.go --mock-server`

✅ If both are running, you're ready! If not, scroll to "Starting From Scratch" below.

---

## Test 1: Extract Users (Pull data FROM an API)

**What this does:** Connects to a fake API, downloads 30 user records, and saves them to a database.

### Step 1: Open Terminal

Press `Cmd + Space`, type "Terminal", and press Enter.

### Step 2: Go to the project folder

```bash
cd "/Users/paul.sweet/strutoix-platform/Rest Connector prototype"
```

### Step 3: Run the extract command

Copy and paste this entire command:

```bash
/opt/homebrew/bin/go run cmd/main.go --config configs/extract-oauth.yaml --verbose
```

### What You'll See

```
2025/10/24 17:20:46 Loading configuration from: configs/extract-oauth.yaml
2025/10/24 17:20:46 Job ID: test-extract-oauth
2025/10/24 17:20:46 Operation: extract
2025/10/24 17:20:46 Starting connector operation...
2025/10/24 17:20:46 Page 1: extracted 10 records (total: 10)
2025/10/24 17:20:46 Page 2: extracted 10 records (total: 20)
2025/10/24 17:20:46 Page 3: extracted 10 records (total: 30)
2025/10/24 17:20:46 Stored 30 total records in Redis
2025/10/24 17:20:46 ✓ Operation completed successfully
```

**What just happened:**
- ✅ The connector logged into the API (using OAuth 2.0)
- ✅ Downloaded users in 3 pages (10 at a time)
- ✅ Saved all 30 users to the database

### Step 4: View the extracted data

```bash
docker-compose exec redis redis-cli GET "test-extract-oauth:rest:users" | head -c 500
```

**What you'll see:** Raw JSON data showing user records like:
```json
[{"id":1,"first_name":"User1","last_name":"LastName1","email":"user1@example.com",...}]
```

---

## Test 2: Load Orders (Push data TO an API)

**What this does:** Takes order data from the database and sends it to a fake API (like creating orders in an e-commerce system).

### Step 1: Prepare test data

First, let's put some fake orders in the database:

```bash
docker-compose exec redis redis-cli SET "test-load-bearer:rest:orders" '[{"customer_id":101,"order_date":"2025-10-23T10:00:00Z","items":[{"product_id":1,"quantity":2}],"total":49.99},{"customer_id":102,"order_date":"2025-10-23T11:00:00Z","items":[{"product_id":2,"quantity":1}],"total":29.99},{"customer_id":103,"order_date":"2025-10-23T12:00:00Z","items":[{"product_id":3,"quantity":3}],"total":89.97}]'
```

**What you'll see:** `OK` (means data was saved successfully)

### Step 2: Run the load command

```bash
/opt/homebrew/bin/go run cmd/main.go --config configs/load-bearer.yaml --verbose
```

### What You'll See

```
2025/10/24 17:21:23 Loading configuration from: configs/load-bearer.yaml
2025/10/24 17:21:23 Job ID: test-load-bearer
2025/10/24 17:21:23 Operation: load
2025/10/24 17:21:23 Reading source data from Redis
2025/10/24 17:21:23 Loaded 3 records from Redis
2025/10/24 17:21:23 Load completed: 3 success, 0 errors
2025/10/24 17:21:23 ✓ Operation completed successfully
```

**What just happened:**
- ✅ The connector read 3 orders from the database
- ✅ Formatted each order for the API
- ✅ Sent all 3 orders successfully (0 errors!)

---

## Test 3: Extract Products (Another example)

Let's try extracting products with a different authentication method:

```bash
/opt/homebrew/bin/go run cmd/main.go --config configs/extract-bearer.yaml --verbose
```

### What You'll See

```
2025/10/24 17:21:36 Operation: extract
2025/10/24 17:21:36 Page 1: extracted 20 records (total: 20)
2025/10/24 17:21:36 Page 2: extracted 20 records (total: 40)
2025/10/24 17:21:36 Stored 40 total records in Redis
2025/10/24 17:21:36 ✓ Operation completed successfully
```

**What just happened:**
- ✅ Used a different login method (bearer token instead of OAuth)
- ✅ Downloaded 40 products in 2 pages
- ✅ Everything worked automatically!

---

## View All Your Data

Want to see what's in the database?

```bash
# List all the data keys
docker-compose exec redis redis-cli KEYS "*"
```

**You'll see:**
```
test-extract-oauth:rest:users
test-extract-bearer:rest:products
test-load-bearer:rest:orders
```

### View specific data

**View users (formatted nicely):**
```bash
docker-compose exec redis redis-cli GET "test-extract-oauth:rest:users" | python3 -m json.tool | head -30
```

**View products (formatted nicely):**
```bash
docker-compose exec redis redis-cli GET "test-extract-bearer:rest:products" | python3 -m json.tool | head -30
```

---

## What's Happening Behind the Scenes?

### The Fake API (Mock Server)

The mock server is pretending to be a real API (like Stripe, Salesforce, etc.). You can see all the requests it received:

```bash
tail -20 /tmp/mock-server.log
```

**You'll see logs like:**
```
POST /oauth/token          ← Getting login token
GET /api/users             ← Downloading users
POST /api/orders           ← Creating orders
GET /api/products          ← Downloading products
```

### The Database (Redis)

Redis is storing all the data between steps. Think of it like a temporary storage area where:
- Extracted data waits before being transformed
- Transformed data waits before being loaded

---

## Starting From Scratch (If needed)

If you need to start fresh or something isn't running:

### 1. Start Redis

```bash
cd "/Users/paul.sweet/strutoix-platform/Rest Connector prototype"
docker-compose up -d
```

**Wait 3 seconds**, then verify:
```bash
docker-compose exec redis redis-cli ping
```

**Expected:** `PONG`

### 2. Start Mock Server

Open a new Terminal window and run:

```bash
cd "/Users/paul.sweet/strutoix-platform/Rest Connector prototype"
/opt/homebrew/bin/go run cmd/main.go --mock-server
```

**Keep this window open!** You'll see:
```
Mock API server starting on :8080
```

### 3. Now run the tests

Go back to your first Terminal window and follow "Test 1" above.

---

## Understanding the Output

### Success Indicators

✅ **Good signs:**
- `✓ Operation completed successfully`
- `Stored X records in Redis`
- `Load completed: X success, 0 errors`
- No error messages in red

❌ **Problem signs:**
- `connection refused`
- `failed to ...`
- `error: ...`

### Reading the Logs

Example log line:
```
2025/10/24 17:20:46 Page 1: extracted 10 records (total: 10)
```

Breaking it down:
- `2025/10/24 17:20:46` = Date and time
- `Page 1` = First page of results
- `extracted 10 records` = Got 10 users/products/etc
- `(total: 10)` = 10 records so far

---

## Common Questions

### Q: Do I need to understand the code?

**A:** No! You're just running it to see it work. The code does all the work automatically.

### Q: Is this using real APIs?

**A:** No, it's using a "mock" (fake) API server running on your computer. This is safe for testing. No real data or real APIs are being called.

### Q: What if I see an error?

**A:** Try these steps:
1. Check Redis is running: `docker ps`
2. Check mock server is running: `ps aux | grep mock-server`
3. Restart both (see "Starting From Scratch" above)

### Q: Can I run this multiple times?

**A:** Yes! Run the commands as many times as you want. Each run will overwrite the previous data.

### Q: What happens to the data?

**A:** It's stored temporarily in Redis on your computer. When you run `docker-compose down`, it's deleted. This is just for testing.

### Q: How do I customize this for my needs?

**A:** You would:
1. Edit the YAML config files (in `configs/` folder)
2. Change the URLs to point to real APIs
3. Update the authentication credentials
4. Change what data fields you want to extract/load

---

## Quick Reference Card

### Run Extract (Get data FROM API)
```bash
cd "/Users/paul.sweet/strutoix-platform/Rest Connector prototype"
/opt/homebrew/bin/go run cmd/main.go --config configs/extract-oauth.yaml
```

### Run Load (Send data TO API)
```bash
cd "/Users/paul.sweet/strutoix-platform/Rest Connector prototype"
/opt/homebrew/bin/go run cmd/main.go --config configs/load-bearer.yaml
```

### View Data
```bash
docker-compose exec redis redis-cli KEYS "*"
docker-compose exec redis redis-cli GET "key-name-here"
```

### See API Logs
```bash
tail -f /tmp/mock-server.log
```

### Stop Everything
```bash
# Stop mock server: Press Ctrl+C in that terminal window
# Stop Redis:
docker-compose down
```

---

## Success! What Now?

If all three tests worked, congratulations! You've seen:

✅ **Authentication** - The connector logged into APIs automatically
✅ **Pagination** - It handled downloading data in chunks
✅ **Data Extraction** - Pulled 70 records from two different endpoints
✅ **Data Loading** - Sent 3 records to an API
✅ **Error Handling** - All operations completed successfully

### Next Steps

1. **Show someone:** Take screenshots of the successful output
2. **Try editing configs:** Open `configs/extract-oauth.yaml` and change `max_pages: 3` to `max_pages: 5`
3. **Explore the code:** Even if you're not a developer, you can see how it's organized
4. **Read the docs:** Check out [QUICKSTART.md](QUICKSTART.md) for more details

---

## Getting Help

If something doesn't work:

1. **Check the logs** - They usually tell you what's wrong
2. **Verify everything is running** - Both Redis and mock server
3. **Try starting fresh** - Stop everything and start from "Starting From Scratch"
4. **Ask for help** - Share the error message you see

---

**Remember:** You don't need to understand HOW it works to see THAT it works! Just follow the steps and watch the magic happen. 🎉

---

**Created:** October 24, 2025
**For:** Non-technical users
**Time to Complete:** 5-10 minutes
**Success Rate:** Should be 100% if Redis and mock server are running
