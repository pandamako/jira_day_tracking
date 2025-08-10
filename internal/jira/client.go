package jira

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
	"time"

	"github.com/artembykov/jira_day_tracking/internal/errors"
	"github.com/artembykov/jira_day_tracking/internal/logger"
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
		return nil, errors.NewConfigError("base URL is required", nil)
	}
	if config.Email == "" {
		return nil, errors.NewConfigError("email is required", nil)
	}
	if config.APIToken == "" {
		return nil, errors.NewConfigError("API token is required", nil)
	}

	// Validate base URL
	parsedURL, err := url.Parse(config.BaseURL)
	if err != nil {
		return nil, errors.NewConfigError("invalid base URL format", err).
			WithDetails(fmt.Sprintf("URL: %s", config.BaseURL))
	}

	// Ensure base URL has proper scheme
	if parsedURL.Scheme == "" {
		return nil, errors.NewConfigError("base URL must include scheme (http:// or https://)", nil).
			WithDetails(fmt.Sprintf("URL: %s", config.BaseURL))
	}

	// Validate it looks like a Jira Cloud URL
	if !strings.Contains(config.BaseURL, "atlassian.net") && !strings.Contains(config.BaseURL, "localhost") {
		logger.Warn("Base URL does not appear to be a standard Jira Cloud instance: %s", config.BaseURL)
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
	var bodyData []byte

	if body != nil {
		var err error
		bodyData, err = json.Marshal(body)
		if err != nil {
			return nil, errors.NewProcessingError("failed to marshal request body", err)
		}
		reqBody = bytes.NewBuffer(bodyData)
	}

	url := c.baseURL + endpoint
	var lastErr error
	const maxRetries = 5

	for attempt := 0; attempt < maxRetries; attempt++ {
		req, err := http.NewRequestWithContext(ctx, method, url, reqBody)
		if err != nil {
			return nil, errors.NewConnectionError("failed to create HTTP request", err).
				WithDetails(fmt.Sprintf("URL: %s", url))
		}

		// Add authentication
		req.SetBasicAuth(c.email, c.apiToken)

		// Set headers
		req.Header.Set("Accept", "application/json")
		req.Header.Set("User-Agent", "jira-day-tracking/1.0")
		if body != nil {
			req.Header.Set("Content-Type", "application/json")
		}

		// Log the request
		c.logRequest(req, bodyData)

		resp, err := c.httpClient.Do(req)
		if err != nil {
			logger.Error("HTTP request failed: %v", err)

			lastErr = errors.NewConnectionError("HTTP request failed", err).
				WithDetails(fmt.Sprintf("Endpoint: %s", endpoint)).
				WithRetryable(true)

			// Don't retry on context cancellation
			if ctx.Err() != nil {
				logger.ErrorWithCause("Request cancelled", ctx.Err())
				return nil, lastErr
			}

			// Log retry attempt
			if attempt < maxRetries-1 {
				logger.LogRetryAttempt(attempt+1, maxRetries, err, fmt.Sprintf("HTTP %s %s", method, endpoint))
				delay := time.Duration(math.Pow(2, float64(attempt))) * time.Second
				select {
				case <-time.After(delay):
					// Reset request body for retry
					if body != nil {
						reqBody = bytes.NewBuffer(bodyData)
					}
					continue
				case <-ctx.Done():
					return nil, errors.NewConnectionError("request cancelled during retry", ctx.Err())
				}
			}
			continue
		}

		// Log the response
		// c.logResponse(resp)

		// Check for rate limiting
		if resp.StatusCode == http.StatusTooManyRequests {
			resp.Body.Close()

			if attempt < maxRetries-1 {
				logger.LogRateLimitHit(fmt.Sprintf("attempt %d/%d", attempt+1, maxRetries))
				delay := time.Duration(math.Pow(2, float64(attempt+1))) * time.Second
				select {
				case <-time.After(delay):
					// Reset request body for retry
					if body != nil {
						reqBody = bytes.NewBuffer(bodyData)
					}
					continue
				case <-ctx.Done():
					resp.Body.Close()
					return nil, errors.NewConnectionError("request cancelled during rate limit retry", ctx.Err())
				}
			}

			// Last attempt failed due to rate limiting
			lastErr = errors.NewRateLimitError(nil).
				WithDetails(fmt.Sprintf("Endpoint: %s, Attempts: %d", endpoint, maxRetries))
			continue
		}

		// Check for server errors that should be retried
		if resp.StatusCode >= 500 && resp.StatusCode < 600 {
			resp.Body.Close()

			if attempt < maxRetries-1 {
				logger.LogRetryAttempt(attempt+1, maxRetries,
					fmt.Errorf("server error: status %d", resp.StatusCode),
					fmt.Sprintf("HTTP %s %s", method, endpoint))
				delay := time.Duration(math.Pow(2, float64(attempt))) * time.Second
				select {
				case <-time.After(delay):
					// Reset request body for retry
					if body != nil {
						reqBody = bytes.NewBuffer(bodyData)
					}
					continue
				case <-ctx.Done():
					return nil, errors.NewConnectionError("request cancelled during server error retry", ctx.Err())
				}
			}

			// Last attempt failed due to server error
			lastErr = errors.NewConnectionError(
				fmt.Sprintf("server error after %d retries", maxRetries),
				fmt.Errorf("HTTP %d", resp.StatusCode)).
				WithDetails(fmt.Sprintf("Endpoint: %s", endpoint))
			continue
		}

		// Success - check for client errors that shouldn't be retried
		if resp.StatusCode >= 400 && resp.StatusCode < 500 {
			// Parse error response for better error messages
			apiErr := c.parseErrorResponse(resp)

			switch resp.StatusCode {
			case http.StatusUnauthorized:
				return nil, errors.NewAuthError("authentication failed", apiErr).
					WithDetails(fmt.Sprintf("Endpoint: %s", endpoint))
			case http.StatusForbidden:
				// Try to extract project from endpoint for better error message
				project := c.extractProjectFromEndpoint(endpoint)
				if project != "" {
					return nil, errors.NewPermissionError(project, apiErr)
				}
				return nil, errors.NewPermissionError("resource", apiErr).
					WithDetails(fmt.Sprintf("Endpoint: %s", endpoint))
			case http.StatusNotFound:
				resource := c.extractResourceFromEndpoint(endpoint)
				return nil, errors.NewNotFoundError(resource, apiErr).
					WithDetails(fmt.Sprintf("Endpoint: %s", endpoint))
			default:
				return nil, errors.NewProcessingError(
					fmt.Sprintf("API request failed with status %d", resp.StatusCode),
					apiErr).WithDetails(fmt.Sprintf("Endpoint: %s", endpoint))
			}
		}

		// Success - return response
		return resp, nil
	}

	// All retries exhausted
	if lastErr != nil {
		logger.LogAPIError(fmt.Sprintf("%s %s", method, endpoint), 0, lastErr)
		return nil, lastErr
	}

	return nil, errors.NewConnectionError("all retry attempts failed", nil).
		WithDetails(fmt.Sprintf("Endpoint: %s, Attempts: %d", endpoint, maxRetries))
}

// logRequest logs detailed information about the HTTP request
func (c *Client) logRequest(req *http.Request, bodyData []byte) {
	logger.Debug("=== HTTP REQUEST ===")
	logger.Debug("Method: %s", req.Method)
	logger.Debug("URL: %s", req.URL.String())

	// Log headers (mask sensitive ones)
	logger.Debug("Headers:")
	for name, values := range req.Header {
		if strings.ToLower(name) == "authorization" {
			logger.Debug("  %s: [MASKED]", name)
		} else {
			for _, value := range values {
				logger.Debug("  %s: %s", name, value)
			}
		}
	}

	// Log request body if present
	if bodyData != nil && len(bodyData) > 0 {
		logger.Debug("Request Body:")
		logger.Debug("%s", string(bodyData))
	}

	// Log raw request dump (with auth masked)
	if dump, err := httputil.DumpRequestOut(req, true); err == nil {
		// Mask authorization header in dump
		dumpStr := string(dump)
		if strings.Contains(dumpStr, "Authorization: Basic") {
			lines := strings.Split(dumpStr, "\n")
			for i, line := range lines {
				if strings.HasPrefix(line, "Authorization: Basic") {
					lines[i] = "Authorization: Basic [MASKED]"
				}
			}
			dumpStr = strings.Join(lines, "\n")
		}
		logger.Debug("Raw Request Dump:")
		logger.Debug("%s", dumpStr)
	}
	logger.Debug("===================")
}

// logResponse logs detailed information about the HTTP response
func (c *Client) logResponse(resp *http.Response) {
	logger.Debug("=== HTTP RESPONSE ===")
	logger.Debug("Status: %s", resp.Status)
	logger.Debug("Status Code: %d", resp.StatusCode)

	// Log response headers
	logger.Debug("Headers:")
	for name, values := range resp.Header {
		for _, value := range values {
			logger.Debug("  %s: %s", name, value)
		}
	}

	// Read and log response body, then restore it
	if resp.Body != nil {
		bodyBytes, err := io.ReadAll(resp.Body)
		resp.Body.Close()

		if err == nil {
			logger.Debug("Response Body:")
			logger.Debug("%s", string(bodyBytes))

			// Restore the body for further reading
			resp.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))
		} else {
			logger.Error("Failed to read response body: %v", err)
		}
	}

	logger.Debug("====================")
}

// parseErrorResponse extracts error information from API response
func (c *Client) parseErrorResponse(resp *http.Response) error {
	if resp.Body == nil {
		return &APIError{
			StatusCode: resp.StatusCode,
			Message:    http.StatusText(resp.StatusCode),
		}
	}

	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return &APIError{
			StatusCode: resp.StatusCode,
			Message:    "failed to read error response",
		}
	}

	var apiErr APIError
	if err := json.Unmarshal(body, &apiErr); err != nil {
		// If we can't parse JSON, use raw body as message
		return &APIError{
			StatusCode: resp.StatusCode,
			Message:    string(body),
		}
	}

	apiErr.StatusCode = resp.StatusCode
	return &apiErr
}

// extractProjectFromEndpoint tries to extract project key from endpoint path
func (c *Client) extractProjectFromEndpoint(endpoint string) string {
	// Look for project parameter in search endpoints
	if strings.Contains(endpoint, "/search") && strings.Contains(endpoint, "project=") {
		parts := strings.Split(endpoint, "project=")
		if len(parts) > 1 {
			projectPart := strings.Split(parts[1], "&")[0]
			projectPart = strings.Trim(projectPart, "\"'")
			return projectPart
		}
	}
	return ""
}

// extractResourceFromEndpoint extracts resource name from endpoint for error messages
func (c *Client) extractResourceFromEndpoint(endpoint string) string {
	parts := strings.Split(endpoint, "/")
	if len(parts) > 0 {
		return parts[len(parts)-1]
	}
	return endpoint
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
