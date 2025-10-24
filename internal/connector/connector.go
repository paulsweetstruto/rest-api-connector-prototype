package connector

import (
	"fmt"
	"net/http"
	"time"

	"rest-connector-prototype/internal/store"
)

// Connector represents the main REST API connector
type Connector struct {
	config         *Config
	store          *store.RedisStore
	client         *http.Client
	auth           Authenticator
	templateEngine *TemplateEngine
}

// NewConnector creates a new REST API connector
func NewConnector(config *Config) (*Connector, error) {
	// Create Redis store
	redisStore, err := store.NewRedisStore(
		config.Redis.Addr,
		config.Redis.Password,
		config.Redis.DB,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create Redis store: %w", err)
	}

	// Create authenticator
	auth, err := CreateAuthenticator(config.Auth)
	if err != nil {
		return nil, fmt.Errorf("failed to create authenticator: %w", err)
	}

	// Create HTTP client
	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	// Create template engine
	templateEngine := NewTemplateEngine(config.JobID)

	return &Connector{
		config:         config,
		store:          redisStore,
		client:         client,
		auth:           auth,
		templateEngine: templateEngine,
	}, nil
}

// Run executes the connector based on the configured operation
func (c *Connector) Run() error {
	switch c.config.Operation {
	case "extract":
		return c.Extract()
	case "load":
		return c.Load()
	default:
		return fmt.Errorf("unsupported operation: %s (must be 'extract' or 'load')", c.config.Operation)
	}
}

// Close closes the connector and releases resources
func (c *Connector) Close() error {
	return c.store.Close()
}
