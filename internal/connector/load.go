package connector

import (
	"bytes"
	"fmt"
	"log"
	"net/http"
	"time"
)

// ErrorRecord represents a failed load operation
type ErrorRecord struct {
	RecordID     string                 `json:"record_id"`
	Request      map[string]interface{} `json:"request"`
	Response     string                 `json:"response"`
	StatusCode   int                    `json:"status_code"`
	ErrorMessage string                 `json:"error_message"`
	Timestamp    time.Time              `json:"timestamp"`
}

// Load performs load operations from Redis to REST APIs
func (c *Connector) Load() error {
	if len(c.config.Loader) == 0 {
		return fmt.Errorf("no loaders configured")
	}

	log.Printf("Starting load operation with %d loader(s)", len(c.config.Loader))

	for _, loader := range c.config.Loader {
		if err := c.runLoader(loader); err != nil {
			return fmt.Errorf("loader '%s' failed: %w", loader.Name, err)
		}
	}

	log.Println("Load operation completed successfully")
	return nil
}

// runLoader executes a single loader configuration
func (c *Connector) runLoader(loader Loader) error {
	log.Printf("Running loader: %s", loader.Name)

	method := loader.Method
	if method == "" {
		method = "POST"
	}

	// Get source data from Redis
	sourceKey := c.templateEngine.InterpolateKey(loader.Source.RedisKey)
	log.Printf("Reading source data from Redis key: %s", sourceKey)

	var sourceData []interface{}
	if err := c.store.GetJSON(sourceKey, &sourceData); err != nil {
		return fmt.Errorf("failed to read source data: %w", err)
	}

	log.Printf("Loaded %d records from Redis", len(sourceData))

	// Track errors
	errors := []ErrorRecord{}
	successCount := 0

	// Process each record
	for i, record := range sourceData {
		// Convert record to map
		recordMap, ok := record.(map[string]interface{})
		if !ok {
			log.Printf("Warning: record %d is not a map, skipping", i)
			continue
		}

		// Load single record
		if err := c.loadSingleRecord(loader, recordMap, method); err != nil {
			log.Printf("Error loading record %d: %v", i, err)

			if loader.ErrorTracking.StoreErrors {
				errRecord := ErrorRecord{
					RecordID:     fmt.Sprintf("record-%d", i),
					Request:      recordMap,
					ErrorMessage: err.Error(),
					Timestamp:    time.Now(),
				}
				errors = append(errors, errRecord)
			}

			if !loader.ErrorTracking.ContinueOnError {
				return fmt.Errorf("failed to load record %d: %w", i, err)
			}
		} else {
			successCount++
		}
	}

	// Store errors if configured
	if loader.ErrorTracking.StoreErrors && len(errors) > 0 {
		errorKey := c.templateEngine.InterpolateKey(loader.ErrorTracking.ErrorKey)
		if err := c.store.Set(errorKey, errors); err != nil {
			log.Printf("Warning: failed to store errors: %v", err)
		} else {
			log.Printf("Stored %d errors in Redis key: %s", len(errors), errorKey)
		}
	}

	log.Printf("Load completed: %d success, %d errors", successCount, len(errors))
	return nil
}

// loadSingleRecord loads a single record to the API
func (c *Connector) loadSingleRecord(loader Loader, record map[string]interface{}, method string) error {
	// Build URL
	reqURL := c.config.BaseURL + loader.URL

	// Interpolate body template
	body, err := c.templateEngine.InterpolateBody(loader.BodyTemplate, record)
	if err != nil {
		return fmt.Errorf("failed to interpolate body template: %w", err)
	}

	// Create HTTP request
	req, err := http.NewRequest(method, reqURL, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	// Add headers
	req.Header.Set("Content-Type", "application/json")
	for k, v := range loader.Headers {
		req.Header.Set(k, v)
	}

	// Add authentication
	if err := c.auth.Authenticate(req); err != nil {
		return fmt.Errorf("authentication failed: %w", err)
	}

	// Execute request
	resp, err := c.client.Do(req)
	if err != nil {
		return fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	// Check response status
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	return nil
}
