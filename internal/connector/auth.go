package connector

import (
	"context"
	"fmt"
	"net/http"
	"sync"
	"time"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/clientcredentials"
)

// Authenticator defines the interface for authentication methods
type Authenticator interface {
	Authenticate(req *http.Request) error
}

// CreateAuthenticator creates an authenticator based on config
func CreateAuthenticator(config AuthConfig) (Authenticator, error) {
	switch config.Type {
	case "oauth2":
		if config.OAuth2 == nil {
			return nil, fmt.Errorf("oauth2 config required for oauth2 auth type")
		}
		return NewOAuth2Authenticator(config.OAuth2), nil
	case "bearer":
		if config.Bearer == nil {
			return nil, fmt.Errorf("bearer config required for bearer auth type")
		}
		return NewBearerAuthenticator(config.Bearer), nil
	case "basic":
		if config.Basic == nil {
			return nil, fmt.Errorf("basic config required for basic auth type")
		}
		return NewBasicAuthenticator(config.Basic), nil
	case "none", "":
		return &NoAuthenticator{}, nil
	default:
		return nil, fmt.Errorf("unsupported auth type: %s", config.Type)
	}
}

// OAuth2Authenticator handles OAuth 2.0 client credentials flow
type OAuth2Authenticator struct {
	config *OAuth2Config
	token  *oauth2.Token
	client *http.Client
	mu     sync.Mutex
}

// NewOAuth2Authenticator creates a new OAuth2 authenticator
func NewOAuth2Authenticator(config *OAuth2Config) *OAuth2Authenticator {
	return &OAuth2Authenticator{
		config: config,
	}
}

// Authenticate adds OAuth2 authentication to the request
func (a *OAuth2Authenticator) Authenticate(req *http.Request) error {
	a.mu.Lock()
	defer a.mu.Unlock()

	// Check if token is valid
	if a.token == nil || !a.token.Valid() {
		if err := a.refreshToken(); err != nil {
			return fmt.Errorf("failed to acquire OAuth2 token: %w", err)
		}
	}

	// Add token to request
	req.Header.Set("Authorization", "Bearer "+a.token.AccessToken)
	return nil
}

// refreshToken acquires a new OAuth2 token
func (a *OAuth2Authenticator) refreshToken() error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Set up OAuth2 client credentials config
	grantType := a.config.GrantType
	if grantType == "" {
		grantType = "client_credentials"
	}

	ccConfig := clientcredentials.Config{
		ClientID:     a.config.ClientID,
		ClientSecret: a.config.ClientSecret,
		TokenURL:     a.config.TokenURL,
		Scopes:       []string{},
	}

	if a.config.Scope != "" {
		ccConfig.Scopes = []string{a.config.Scope}
	}

	// Get token
	token, err := ccConfig.Token(ctx)
	if err != nil {
		return fmt.Errorf("failed to get OAuth2 token: %w", err)
	}

	a.token = token
	a.client = ccConfig.Client(ctx)

	return nil
}

// BearerAuthenticator handles bearer token authentication
type BearerAuthenticator struct {
	token        string
	headerName   string
	headerPrefix string
}

// NewBearerAuthenticator creates a new bearer token authenticator
func NewBearerAuthenticator(config *BearerConfig) *BearerAuthenticator {
	headerName := config.HeaderName
	if headerName == "" {
		headerName = "Authorization"
	}

	headerPrefix := config.HeaderPrefix
	if headerPrefix == "" {
		headerPrefix = "Bearer"
	}

	return &BearerAuthenticator{
		token:        config.Token,
		headerName:   headerName,
		headerPrefix: headerPrefix,
	}
}

// Authenticate adds bearer token to the request
func (a *BearerAuthenticator) Authenticate(req *http.Request) error {
	value := a.headerPrefix + " " + a.token
	req.Header.Set(a.headerName, value)
	return nil
}

// BasicAuthenticator handles HTTP basic authentication
type BasicAuthenticator struct {
	username string
	password string
}

// NewBasicAuthenticator creates a new basic authenticator
func NewBasicAuthenticator(config *BasicAuthConfig) *BasicAuthenticator {
	return &BasicAuthenticator{
		username: config.Username,
		password: config.Password,
	}
}

// Authenticate adds basic auth to the request
func (a *BasicAuthenticator) Authenticate(req *http.Request) error {
	req.SetBasicAuth(a.username, a.password)
	return nil
}

// NoAuthenticator is a no-op authenticator
type NoAuthenticator struct{}

// Authenticate does nothing for no auth
func (a *NoAuthenticator) Authenticate(req *http.Request) error {
	return nil
}
