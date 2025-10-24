package connector

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
)

var (
	// Regex to match {{variable}} patterns
	templateVarRegex = regexp.MustCompile(`\{\{([^}]+)\}\}`)
)

// TemplateEngine handles template interpolation
type TemplateEngine struct {
	jobID string
}

// NewTemplateEngine creates a new template engine
func NewTemplateEngine(jobID string) *TemplateEngine {
	return &TemplateEngine{
		jobID: jobID,
	}
}

// Interpolate replaces template variables in a string with values from data
func (t *TemplateEngine) Interpolate(template string, data map[string]interface{}) (string, error) {
	result := template

	// Find all template variables
	matches := templateVarRegex.FindAllStringSubmatch(template, -1)

	for _, match := range matches {
		if len(match) < 2 {
			continue
		}

		placeholder := match[0] // e.g., "{{customer_id}}"
		varName := strings.TrimSpace(match[1]) // e.g., "customer_id"

		// Handle special variables
		if varName == "jobId" {
			result = strings.ReplaceAll(result, placeholder, t.jobID)
			continue
		}

		// Get value from data
		value, exists := data[varName]
		if !exists {
			return "", fmt.Errorf("template variable not found in data: %s", varName)
		}

		// Convert value to string representation
		valueStr, err := t.valueToString(value)
		if err != nil {
			return "", fmt.Errorf("failed to convert value for %s: %w", varName, err)
		}

		result = strings.ReplaceAll(result, placeholder, valueStr)
	}

	return result, nil
}

// InterpolateKey interpolates a Redis key template
func (t *TemplateEngine) InterpolateKey(keyTemplate string) string {
	return strings.ReplaceAll(keyTemplate, "{{jobId}}", t.jobID)
}

// valueToString converts a value to its string representation
func (t *TemplateEngine) valueToString(value interface{}) (string, error) {
	switch v := value.(type) {
	case string:
		// For strings, use quoted format
		return fmt.Sprintf(`"%s"`, v), nil
	case int, int32, int64, float32, float64, bool:
		// For numbers and booleans, use direct format (no quotes)
		return fmt.Sprintf("%v", v), nil
	case map[string]interface{}, []interface{}:
		// For objects and arrays, marshal to JSON
		jsonBytes, err := json.Marshal(v)
		if err != nil {
			return "", err
		}
		return string(jsonBytes), nil
	case nil:
		return "null", nil
	default:
		// Fallback: marshal to JSON
		jsonBytes, err := json.Marshal(v)
		if err != nil {
			return "", err
		}
		return string(jsonBytes), nil
	}
}

// InterpolateBody interpolates a body template and returns valid JSON
func (t *TemplateEngine) InterpolateBody(template string, data map[string]interface{}) ([]byte, error) {
	// First, interpolate the template
	interpolated, err := t.Interpolate(template, data)
	if err != nil {
		return nil, err
	}

	// Validate that the result is valid JSON
	var result interface{}
	if err := json.Unmarshal([]byte(interpolated), &result); err != nil {
		return nil, fmt.Errorf("interpolated body is not valid JSON: %w", err)
	}

	// Re-marshal to ensure proper formatting
	return json.Marshal(result)
}
