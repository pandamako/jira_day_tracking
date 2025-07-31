package jira

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"time"
)

// Client represents a Jira HTTP client
type Client struct {
	baseURL    string
	email      string
	apiToken   string
	httpClient *http.Client
}

// ClientConfig holds configuration for the Jira client
type ClientConfig struct {
	BaseURL   string
	Email     string
	APIToken  string
	Timeout   time.Duration
	UserAgent string
}

// APIError represents an error returned by the Jira API
type APIError struct {
	StatusCode int      `json:"statusCode"`
	Message    string   `json:"message"`
	Errors     []string `json:"errorMessages"`
}

// Error implements the error interface
func (e *APIError) Error() string {
	if len(e.Errors) > 0 {
		return fmt.Sprintf("Jira API error (status %d): %s", e.StatusCode, e.Errors[0])
	}
	if e.Message != "" {
		return fmt.Sprintf("Jira API error (status %d): %s", e.StatusCode, e.Message)
	}
	return fmt.Sprintf("Jira API error (status %d)", e.StatusCode)
}

// IsNotFound returns true if the error indicates a 404 Not Found
func (e *APIError) IsNotFound() bool {
	return e.StatusCode == http.StatusNotFound
}

// IsForbidden returns true if the error indicates a 403 Forbidden
func (e *APIError) IsForbidden() bool {
	return e.StatusCode == http.StatusForbidden
}

// IsUnauthorized returns true if the error indicates a 401 Unauthorized
func (e *APIError) IsUnauthorized() bool {
	return e.StatusCode == http.StatusUnauthorized
}

// IsRateLimited returns true if the error indicates rate limiting
func (e *APIError) IsRateLimited() bool {
	return e.StatusCode == http.StatusTooManyRequests
}

// NewClient creates a new Jira client
func NewClient(config ClientConfig) (*Client, error) {
	if config.BaseURL == "" {
		return nil, fmt.Errorf("base URL is required")
	}
	if config.Email == "" {
		return nil, fmt.Errorf("email is required")
	}
	if config.APIToken == "" {
		return nil, fmt.Errorf("API token is required")
	}

	// Validate base URL
	_, err := url.Parse(config.BaseURL)
	if err != nil {
		return nil, fmt.Errorf("invalid base URL: %w", err)
	}

	timeout := config.Timeout
	if timeout == 0 {
		timeout = 30 * time.Second
	}

	userAgent := config.UserAgent
	if userAgent == "" {
		userAgent = "jira-day-tracking/1.0"
	}

	httpClient := &http.Client{
		Timeout: timeout,
	}

	return &Client{
		baseURL:    config.BaseURL,
		email:      config.Email,
		apiToken:   config.APIToken,
		httpClient: httpClient,
	}, nil
}

// makeRequest performs an HTTP request with authentication and retry logic
func (c *Client) makeRequest(ctx context.Context, method, endpoint string, body interface{}) (*http.Response, error) {
	var reqBody io.Reader

	if body != nil {
		jsonData, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal request body: %w", err)
		}
		reqBody = bytes.NewBuffer(jsonData)
	}

	url := c.baseURL + endpoint

	var lastErr error
	const maxRetries = 5

	for attempt := 0; attempt < maxRetries; attempt++ {
		req, err := http.NewRequestWithContext(ctx, method, url, reqBody)
		if err != nil {
			return nil, fmt.Errorf("failed to create request: %w", err)
		}

		// Add authentication
		req.SetBasicAuth(c.email, c.apiToken)

		// Set headers
		req.Header.Set("Accept", "application/json")
		req.Header.Set("User-Agent", "jira-day-tracking/1.0")
		if body != nil {
			req.Header.Set("Content-Type", "application/json")
		}

		resp, err := c.httpClient.Do(req)
		if err != nil {
			lastErr = fmt.Errorf("HTTP request failed: %w", err)

			// Don't retry on context cancellation or client errors
			if ctx.Err() != nil {
				return nil, lastErr
			}

			// Calculate backoff delay
			if attempt < maxRetries-1 {
				delay := time.Duration(math.Pow(2, float64(attempt))) * time.Second
				select {
				case <-time.After(delay):
					// Reset request body for retry
					if body != nil {
						jsonData, _ := json.Marshal(body)
						reqBody = bytes.NewBuffer(jsonData)
					}
					continue
				case <-ctx.Done():
					return nil, ctx.Err()
				}
			}
			continue
		}

		// Check for rate limiting
		if resp.StatusCode == http.StatusTooManyRequests {
			resp.Body.Close()

			if attempt < maxRetries-1 {
				// Exponential backoff for rate limiting
				delay := time.Duration(math.Pow(2, float64(attempt+1))) * time.Second
				select {
				case <-time.After(delay):
					// Reset request body for retry
					if body != nil {
						jsonData, _ := json.Marshal(body)
						reqBody = bytes.NewBuffer(jsonData)
					}
					continue
				case <-ctx.Done():
					resp.Body.Close()
					return nil, ctx.Err()
				}
			}

			// Last attempt failed due to rate limiting
			lastErr = &APIError{
				StatusCode: resp.StatusCode,
				Message:    "Rate limit exceeded after 5 retries",
			}
			continue
		}

		// Check for server errors that should be retried
		if resp.StatusCode >= 500 && resp.StatusCode < 600 {
			resp.Body.Close()

			if attempt < maxRetries-1 {
				delay := time.Duration(math.Pow(2, float64(attempt))) * time.Second
				select {
				case <-time.After(delay):
					// Reset request body for retry
					if body != nil {
						jsonData, _ := json.Marshal(body)
						reqBody = bytes.NewBuffer(jsonData)
					}
					continue
				case <-ctx.Done():
					return nil, ctx.Err()
				}
			}

			lastErr = &APIError{
				StatusCode: resp.StatusCode,
				Message:    "Server error after retries",
			}
			continue
		}

		// For other status codes (success, client errors), return immediately
		return resp, nil
	}

	// If we get here, all retries failed
	if lastErr != nil {
		return nil, lastErr
	}

	return nil, fmt.Errorf("request failed after %d attempts", maxRetries)
}

// Get performs a GET request
func (c *Client) Get(ctx context.Context, endpoint string) (*http.Response, error) {
	return c.makeRequest(ctx, http.MethodGet, endpoint, nil)
}

// Post performs a POST request
func (c *Client) Post(ctx context.Context, endpoint string, body interface{}) (*http.Response, error) {
	return c.makeRequest(ctx, http.MethodPost, endpoint, body)
}

// ParseAPIError parses error response from Jira API
func ParseAPIError(resp *http.Response) error {
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return &APIError{
			StatusCode: resp.StatusCode,
			Message:    "Failed to read error response",
		}
	}

	var apiErr APIError
	apiErr.StatusCode = resp.StatusCode

	// Try to parse JSON error response
	if err := json.Unmarshal(body, &apiErr); err != nil {
		// If JSON parsing fails, use the raw body as message
		apiErr.Message = string(body)
	}

	return &apiErr
}

// CheckResponse checks HTTP response for errors
func CheckResponse(resp *http.Response) error {
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return nil
	}

	return ParseAPIError(resp)
}

// GetBaseURL returns the base URL (for testing)
func (c *Client) GetBaseURL() string {
	return c.baseURL
}

// GetEmail returns the email (for testing)
func (c *Client) GetEmail() string {
	return c.email
}

// GetAPIToken returns the API token (for testing)
func (c *Client) GetAPIToken() string {
	return c.apiToken
}

// Close closes the underlying HTTP client connections
func (c *Client) Close() {
	if transport, ok := c.httpClient.Transport.(*http.Transport); ok {
		transport.CloseIdleConnections()
	}
}
