package mock

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"time"
)

// Server represents the mock API server
type Server struct {
	addr string
}

// NewServer creates a new mock API server
func NewServer(addr string) *Server {
	return &Server{addr: addr}
}

// Start starts the mock API server
func (s *Server) Start() error {
	mux := http.NewServeMux()

	// OAuth endpoints
	mux.HandleFunc("/oauth/token", s.handleOAuthToken)

	// Data endpoints
	mux.HandleFunc("/api/users", s.handleUsers)
	mux.HandleFunc("/api/products", s.handleProducts)
	mux.HandleFunc("/api/orders", s.handleOrders)

	// Error simulation endpoints
	mux.HandleFunc("/api/error/500", s.handleError500)
	mux.HandleFunc("/api/error/401", s.handleError401)

	log.Printf("Mock API server starting on %s", s.addr)
	return http.ListenAndServe(s.addr, s.logMiddleware(mux))
}

// logMiddleware logs all requests
func (s *Server) logMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("%s %s", r.Method, r.URL.Path)
		next.ServeHTTP(w, r)
	})
}

// handleOAuthToken handles OAuth 2.0 token requests
func (s *Server) handleOAuthToken(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Accept any credentials for testing
	response := map[string]interface{}{
		"access_token": "mock-access-token-" + strconv.FormatInt(time.Now().Unix(), 10),
		"token_type":   "Bearer",
		"expires_in":   3600,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// handleUsers handles user listing with pagination
func (s *Server) handleUsers(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Check authentication
	if !s.checkAuth(r, w) {
		return
	}

	// Parse pagination params
	limitStr := r.URL.Query().Get("limit")
	offsetStr := r.URL.Query().Get("offset")

	limit := 10
	offset := 0

	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil {
			limit = l
		}
	}
	if offsetStr != "" {
		if o, err := strconv.Atoi(offsetStr); err == nil {
			offset = o
		}
	}

	// Generate mock users
	totalUsers := 50
	users := []map[string]interface{}{}

	for i := offset; i < offset+limit && i < totalUsers; i++ {
		users = append(users, map[string]interface{}{
			"id":         i + 1,
			"first_name": fmt.Sprintf("User%d", i+1),
			"last_name":  fmt.Sprintf("LastName%d", i+1),
			"email":      fmt.Sprintf("user%d@example.com", i+1),
			"created_at": time.Now().Add(-time.Duration(i) * 24 * time.Hour).Format(time.RFC3339),
		})
	}

	response := map[string]interface{}{
		"data":   users,
		"total":  totalUsers,
		"limit":  limit,
		"offset": offset,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// handleProducts handles product listing with pagination
func (s *Server) handleProducts(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Check authentication
	if !s.checkAuth(r, w) {
		return
	}

	// Parse pagination params
	limitStr := r.URL.Query().Get("limit")
	offsetStr := r.URL.Query().Get("offset")

	limit := 20
	offset := 0

	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil {
			limit = l
		}
	}
	if offsetStr != "" {
		if o, err := strconv.Atoi(offsetStr); err == nil {
			offset = o
		}
	}

	// Generate mock products
	totalProducts := 100
	products := []map[string]interface{}{}

	for i := offset; i < offset+limit && i < totalProducts; i++ {
		products = append(products, map[string]interface{}{
			"id":          i + 1,
			"name":        fmt.Sprintf("Product %d", i+1),
			"price":       float64((i+1)*10) + 0.99,
			"category":    []string{"electronics", "furniture", "clothing"}[i%3],
			"in_stock":    i%5 != 0,
			"description": fmt.Sprintf("This is a description for product %d", i+1),
		})
	}

	response := map[string]interface{}{
		"data":   products,
		"total":  totalProducts,
		"limit":  limit,
		"offset": offset,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// handleOrders handles order creation
func (s *Server) handleOrders(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Check authentication
	if !s.checkAuth(r, w) {
		return
	}

	// Parse request body
	var orderData map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&orderData); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	// Create response
	response := map[string]interface{}{
		"id":         fmt.Sprintf("order-%d", time.Now().Unix()),
		"status":     "created",
		"created_at": time.Now().Format(time.RFC3339),
		"data":       orderData,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(response)
}

// handleError500 simulates a 500 error
func (s *Server) handleError500(w http.ResponseWriter, r *http.Request) {
	http.Error(w, "Internal Server Error", http.StatusInternalServerError)
}

// handleError401 simulates a 401 error
func (s *Server) handleError401(w http.ResponseWriter, r *http.Request) {
	http.Error(w, "Unauthorized", http.StatusUnauthorized)
}

// checkAuth checks for valid authentication
func (s *Server) checkAuth(r *http.Request, w http.ResponseWriter) bool {
	auth := r.Header.Get("Authorization")
	if auth == "" {
		http.Error(w, "Unauthorized: missing authorization header", http.StatusUnauthorized)
		return false
	}

	// Accept any bearer token for testing
	return true
}
