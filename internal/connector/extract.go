package connector

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/url"

	"github.com/tidwall/gjson"
)

// Extract performs extract operations from REST APIs to Redis
func (c *Connector) Extract() error {
	if len(c.config.Extractor) == 0 {
		return fmt.Errorf("no extractors configured")
	}

	log.Printf("Starting extract operation with %d extractor(s)", len(c.config.Extractor))

	for _, extractor := range c.config.Extractor {
		if err := c.runExtractor(extractor); err != nil {
			return fmt.Errorf("extractor '%s' failed: %w", extractor.Name, err)
		}
	}

	log.Println("Extract operation completed successfully")
	return nil
}

// runExtractor executes a single extractor configuration
func (c *Connector) runExtractor(extractor Extractor) error {
	log.Printf("Running extractor: %s", extractor.Name)

	method := extractor.Method
	if method == "" {
		method = "GET"
	}

	// Build base URL
	baseURL := c.config.BaseURL + extractor.URL

	// Handle pagination
	if extractor.Pagination != nil && extractor.Pagination.Type != "none" {
		return c.extractWithPagination(extractor, baseURL, method)
	}

	// Single request without pagination
	results, err := c.extractSingleRequest(extractor, baseURL, method, nil)
	if err != nil {
		return err
	}

	// Store results in Redis
	storeKey := c.templateEngine.InterpolateKey(extractor.Response.StoreKey)
	if err := c.store.Set(storeKey, results); err != nil {
		return fmt.Errorf("failed to store results: %w", err)
	}

	log.Printf("Stored %d records in Redis key: %s", len(results), storeKey)
	return nil
}

// extractWithPagination handles paginated extraction
func (c *Connector) extractWithPagination(extractor Extractor, baseURL, method string) error {
	pagination := extractor.Pagination
	allResults := []interface{}{}

	page := 0
	offset := 0

	for {
		if pagination.MaxPages > 0 && page >= pagination.MaxPages {
			log.Printf("Reached max pages limit (%d)", pagination.MaxPages)
			break
		}

		// Build query params for this page
		queryParams := make(map[string]any)
		for k, v := range extractor.QueryParams {
			queryParams[k] = v
		}

		// Add pagination params
		switch pagination.Type {
		case "offset":
			queryParams[pagination.LimitParam] = pagination.Limit
			queryParams[pagination.OffsetParam] = offset
		default:
			return fmt.Errorf("unsupported pagination type: %s", pagination.Type)
		}

		// Make request
		results, err := c.extractSingleRequest(extractor, baseURL, method, queryParams)
		if err != nil {
			return err
		}

		// Check if we got any results
		if len(results) == 0 {
			log.Printf("No more results, stopping pagination")
			break
		}

		// Add results to collection
		allResults = append(allResults, results...)

		log.Printf("Page %d: extracted %d records (total: %d)", page+1, len(results), len(allResults))

		// Check if we got fewer results than the limit (last page)
		if len(results) < pagination.Limit {
			log.Printf("Received fewer results than limit, assuming last page")
			break
		}

		page++
		offset += pagination.Limit
	}

	// Store all results in Redis
	storeKey := c.templateEngine.InterpolateKey(extractor.Response.StoreKey)
	if err := c.store.Set(storeKey, allResults); err != nil {
		return fmt.Errorf("failed to store results: %w", err)
	}

	log.Printf("Stored %d total records in Redis key: %s", len(allResults), storeKey)
	return nil
}

// extractSingleRequest makes a single HTTP request and extracts data
func (c *Connector) extractSingleRequest(extractor Extractor, baseURL, method string, queryParams map[string]any) ([]interface{}, error) {
	// Build URL with query params
	reqURL, err := url.Parse(baseURL)
	if err != nil {
		return nil, fmt.Errorf("invalid URL: %w", err)
	}

	// Merge query params
	params := reqURL.Query()
	for k, v := range extractor.QueryParams {
		params.Add(k, fmt.Sprintf("%v", v))
	}
	for k, v := range queryParams {
		params.Set(k, fmt.Sprintf("%v", v))
	}
	reqURL.RawQuery = params.Encode()

	// Create HTTP request
	req, err := http.NewRequest(method, reqURL.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Add headers
	for k, v := range extractor.Headers {
		req.Header.Set(k, v)
	}

	// Add authentication
	if err := c.auth.Authenticate(req); err != nil {
		return nil, fmt.Errorf("authentication failed: %w", err)
	}

	// Execute request
	resp, err := c.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	// Check response status
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	// Parse response body
	var responseBody interface{}
	if err := json.NewDecoder(resp.Body).Decode(&responseBody); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	// Convert to JSON for gjson
	responseJSON, err := json.Marshal(responseBody)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal response: %w", err)
	}

	// Extract data using JSONPath
	dataPath := extractor.Response.DataPath
	if dataPath == "" {
		dataPath = "$"
	}

	result := gjson.GetBytes(responseJSON, dataPath)
	if !result.Exists() {
		return nil, fmt.Errorf("data path not found: %s", dataPath)
	}

	// Convert to slice of interfaces
	var data []interface{}
	if err := json.Unmarshal([]byte(result.Raw), &data); err != nil {
		// If it's not an array, wrap it in one
		var single interface{}
		if err := json.Unmarshal([]byte(result.Raw), &single); err != nil {
			return nil, fmt.Errorf("failed to parse data: %w", err)
		}
		data = []interface{}{single}
	}

	return data, nil
}
