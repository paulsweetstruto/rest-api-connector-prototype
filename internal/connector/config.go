package connector

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// Config represents the main configuration structure
type Config struct {
	Operation string       `yaml:"operation"` // "extract" or "load"
	JobID     string       `yaml:"job_id"`    // Optional, auto-generated if not provided
	BaseURL   string       `yaml:"base_url"`
	Auth      AuthConfig   `yaml:"auth"`
	Redis     RedisConfig  `yaml:"redis"`
	Extractor []Extractor  `yaml:"extractor,omitempty"`
	Loader    []Loader     `yaml:"loader,omitempty"`
}

// AuthConfig defines authentication configuration
type AuthConfig struct {
	Type   string            `yaml:"type"` // "oauth2", "bearer", "basic", "none"
	OAuth2 *OAuth2Config     `yaml:"oauth2,omitempty"`
	Bearer *BearerConfig     `yaml:"bearer,omitempty"`
	Basic  *BasicAuthConfig  `yaml:"basic,omitempty"`
}

// OAuth2Config for OAuth 2.0 client credentials flow
type OAuth2Config struct {
	ClientID     string `yaml:"client_id"`
	ClientSecret string `yaml:"client_secret"`
	TokenURL     string `yaml:"token_url"`
	GrantType    string `yaml:"grant_type"` // Default: "client_credentials"
	Scope        string `yaml:"scope,omitempty"`
}

// BearerConfig for bearer token authentication
type BearerConfig struct {
	Token        string `yaml:"token"`
	HeaderName   string `yaml:"header_name"`   // Default: "Authorization"
	HeaderPrefix string `yaml:"header_prefix"` // Default: "Bearer"
}

// BasicAuthConfig for HTTP basic authentication
type BasicAuthConfig struct {
	Username string `yaml:"username"`
	Password string `yaml:"password"`
}

// RedisConfig defines Redis connection settings
type RedisConfig struct {
	Addr     string `yaml:"addr"`     // Default: "localhost:6379"
	Password string `yaml:"password"` // Default: ""
	DB       int    `yaml:"db"`       // Default: 0
}

// Extractor defines an extract operation configuration
type Extractor struct {
	Name        string            `yaml:"name"`
	URL         string            `yaml:"url"`
	Method      string            `yaml:"method"`      // Default: "GET"
	Headers     map[string]string `yaml:"headers,omitempty"`
	QueryParams map[string]any    `yaml:"query_params,omitempty"`
	Pagination  *Pagination       `yaml:"pagination,omitempty"`
	Response    ResponseConfig    `yaml:"response"`
}

// Pagination defines pagination strategy
type Pagination struct {
	Type        string `yaml:"type"` // "offset", "cursor", "link_header", "none"
	LimitParam  string `yaml:"limit_param,omitempty"`
	OffsetParam string `yaml:"offset_param,omitempty"`
	Limit       int    `yaml:"limit"`
	MaxPages    int    `yaml:"max_pages"`
}

// ResponseConfig defines how to parse and store responses
type ResponseConfig struct {
	DataPath string `yaml:"data_path"` // JSONPath to data array
	StoreKey string `yaml:"store_key"` // Redis key template
}

// Loader defines a load operation configuration
type Loader struct {
	Name          string        `yaml:"name"`
	URL           string        `yaml:"url"`
	Method        string        `yaml:"method"` // Default: "POST"
	Headers       map[string]string `yaml:"headers,omitempty"`
	Source        SourceConfig  `yaml:"source"`
	BodyTemplate  string        `yaml:"body_template"`
	Batch         *BatchConfig  `yaml:"batch,omitempty"`
	ErrorTracking ErrorTracking `yaml:"error_tracking"`
}

// SourceConfig defines where to get data for loading
type SourceConfig struct {
	RedisKey string `yaml:"redis_key"` // Redis key template
	DataPath string `yaml:"data_path"` // JSONPath within Redis data
}

// BatchConfig defines batch operation settings
type BatchConfig struct {
	Enabled     bool   `yaml:"enabled"`
	Size        int    `yaml:"size"`
	Endpoint    string `yaml:"endpoint,omitempty"`    // Optional batch endpoint
	BodyWrapper string `yaml:"body_wrapper,omitempty"` // Wrap array in object field
}

// ErrorTracking defines error handling configuration
type ErrorTracking struct {
	StoreErrors     bool   `yaml:"store_errors"`
	ErrorKey        string `yaml:"error_key"`
	ContinueOnError bool   `yaml:"continue_on_error"`
}

// LoadConfig loads configuration from a YAML file
func LoadConfig(filePath string) (*Config, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var config Config
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse config YAML: %w", err)
	}

	// Apply defaults
	if config.Redis.Addr == "" {
		config.Redis.Addr = "localhost:6379"
	}

	return &config, nil
}
