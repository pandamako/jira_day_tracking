package jira

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/artembykov/jira_day_tracking/internal/jira"
)

func TestNewClient(t *testing.T) {
	tests := []struct {
		name        string
		config      jira.ClientConfig
		wantErr     bool
		errContains string
	}{
		{
			name: "valid config",
			config: jira.ClientConfig{
				BaseURL:  "https://example.atlassian.net",
				Email:    "test@example.com",
				APIToken: "token123",
			},
			wantErr: false,
		},
		{
			name: "missing base URL",
			config: jira.ClientConfig{
				Email:    "test@example.com",
				APIToken: "token123",
			},
			wantErr:     true,
			errContains: "base URL is required",
		},
		{
			name: "missing email",
			config: jira.ClientConfig{
				BaseURL:  "https://example.atlassian.net",
				APIToken: "token123",
			},
			wantErr:     true,
			errContains: "email is required",
		},
		{
			name: "missing API token",
			config: jira.ClientConfig{
				BaseURL: "https://example.atlassian.net",
				Email:   "test@example.com",
			},
			wantErr:     true,
			errContains: "API token is required",
		},
		{
			name: "invalid base URL",
			config: jira.ClientConfig{
				BaseURL:  "://invalid-url",
				Email:    "test@example.com",
				APIToken: "token123",
			},
			wantErr:     true,
			errContains: "invalid base URL",
		},
		{
			name: "custom timeout and user agent",
			config: jira.ClientConfig{
				BaseURL:   "https://example.atlassian.net",
				Email:     "test@example.com",
				APIToken:  "token123",
				Timeout:   10 * time.Second,
				UserAgent: "custom-agent/1.0",
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, err := jira.NewClient(tt.config)

			if tt.wantErr {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.errContains)
				assert.Nil(t, client)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, client)
				assert.Equal(t, tt.config.BaseURL, client.GetBaseURL())
				assert.Equal(t, tt.config.Email, client.GetEmail())
				assert.Equal(t, tt.config.APIToken, client.GetAPIToken())
			}
		})
	}
}

func TestAPIError(t *testing.T) {
	tests := []struct {
		name     string
		apiError jira.APIError
		wantMsg  string
	}{
		{
			name: "error with message",
			apiError: jira.APIError{
				StatusCode: 400,
				Message:    "Bad request",
			},
			wantMsg: "Jira API error (status 400): Bad request",
		},
		{
			name: "error with error messages",
			apiError: jira.APIError{
				StatusCode: 404,
				Errors:     []string{"Project not found"},
			},
			wantMsg: "Jira API error (status 404): Project not found",
		},
		{
			name: "error with status code only",
			apiError: jira.APIError{
				StatusCode: 500,
			},
			wantMsg: "Jira API error (status 500)",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.wantMsg, tt.apiError.Error())
		})
	}
}

func TestAPIErrorMethods(t *testing.T) {
	tests := []struct {
		name           string
		statusCode     int
		isNotFound     bool
		isForbidden    bool
		isUnauthorized bool
		isRateLimited  bool
	}{
		{
			name:       "404 Not Found",
			statusCode: 404,
			isNotFound: true,
		},
		{
			name:        "403 Forbidden",
			statusCode:  403,
			isForbidden: true,
		},
		{
			name:           "401 Unauthorized",
			statusCode:     401,
			isUnauthorized: true,
		},
		{
			name:          "429 Too Many Requests",
			statusCode:    429,
			isRateLimited: true,
		},
		{
			name:       "200 OK",
			statusCode: 200,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := &jira.APIError{StatusCode: tt.statusCode}
			assert.Equal(t, tt.isNotFound, err.IsNotFound())
			assert.Equal(t, tt.isForbidden, err.IsForbidden())
			assert.Equal(t, tt.isUnauthorized, err.IsUnauthorized())
			assert.Equal(t, tt.isRateLimited, err.IsRateLimited())
		})
	}
}

func TestClient_makeRequest_Success(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Verify authentication
		username, password, ok := r.BasicAuth()
		assert.True(t, ok)
		assert.Equal(t, "test@example.com", username)
		assert.Equal(t, "token123", password)

		// Verify headers
		assert.Equal(t, "application/json", r.Header.Get("Accept"))
		assert.Equal(t, "jira-day-tracking/1.0", r.Header.Get("User-Agent"))

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{"result": "success"})
	}))
	defer server.Close()

	client, err := jira.NewClient(jira.ClientConfig{
		BaseURL:  server.URL,
		Email:    "test@example.com",
		APIToken: "token123",
	})
	require.NoError(t, err)

	ctx := context.Background()
	resp, err := client.Get(ctx, "/test")
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	resp.Body.Close()
}

func TestClient_makeRequest_WithBody(t *testing.T) {
	requestBody := map[string]string{"key": "value"}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Verify content type for POST with body
		assert.Equal(t, "application/json", r.Header.Get("Content-Type"))

		// Read and verify body
		var receivedBody map[string]string
		err := json.NewDecoder(r.Body).Decode(&receivedBody)
		assert.NoError(t, err)
		assert.Equal(t, requestBody, receivedBody)

		w.WriteHeader(http.StatusCreated)
	}))
	defer server.Close()

	client, err := jira.NewClient(jira.ClientConfig{
		BaseURL:  server.URL,
		Email:    "test@example.com",
		APIToken: "token123",
	})
	require.NoError(t, err)

	ctx := context.Background()
	resp, err := client.Post(ctx, "/test", requestBody)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusCreated, resp.StatusCode)
	resp.Body.Close()
}

func TestClient_makeRequest_RateLimit_Retry(t *testing.T) {
	callCount := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		callCount++
		if callCount < 3 {
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{"result": "success"})
	}))
	defer server.Close()

	client, err := jira.NewClient(jira.ClientConfig{
		BaseURL:  server.URL,
		Email:    "test@example.com",
		APIToken: "token123",
	})
	require.NoError(t, err)

	ctx := context.Background()
	resp, err := client.Get(ctx, "/test")
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Equal(t, 3, callCount) // Should have retried 2 times
	resp.Body.Close()
}

func TestClient_makeRequest_RateLimit_MaxRetries(t *testing.T) {
	callCount := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		callCount++
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	defer server.Close()

	client, err := jira.NewClient(jira.ClientConfig{
		BaseURL:  server.URL,
		Email:    "test@example.com",
		APIToken: "token123",
	})
	require.NoError(t, err)

	ctx := context.Background()
	_, err = client.Get(ctx, "/test")
	assert.Error(t, err)

	var apiErr *jira.APIError
	assert.ErrorAs(t, err, &apiErr)
	assert.True(t, apiErr.IsRateLimited())
	assert.Contains(t, err.Error(), "Rate limit exceeded")
	assert.Equal(t, 5, callCount) // Should have tried 5 times
}

func TestClient_makeRequest_ServerError_Retry(t *testing.T) {
	callCount := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		callCount++
		if callCount < 2 {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{"result": "success"})
	}))
	defer server.Close()

	client, err := jira.NewClient(jira.ClientConfig{
		BaseURL:  server.URL,
		Email:    "test@example.com",
		APIToken: "token123",
	})
	require.NoError(t, err)

	ctx := context.Background()
	resp, err := client.Get(ctx, "/test")
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Equal(t, 2, callCount) // Should have retried once
	resp.Body.Close()
}

func TestClient_makeRequest_ClientError_NoRetry(t *testing.T) {
	callCount := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		callCount++
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"errorMessages": []string{"Project not found"},
		})
	}))
	defer server.Close()

	client, err := jira.NewClient(jira.ClientConfig{
		BaseURL:  server.URL,
		Email:    "test@example.com",
		APIToken: "token123",
	})
	require.NoError(t, err)

	ctx := context.Background()
	resp, err := client.Get(ctx, "/test")
	assert.NoError(t, err) // makeRequest doesn't return error for client errors
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	assert.Equal(t, 1, callCount) // Should not retry client errors
	resp.Body.Close()
}

func TestClient_makeRequest_ContextCancellation(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(100 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client, err := jira.NewClient(jira.ClientConfig{
		BaseURL:  server.URL,
		Email:    "test@example.com",
		APIToken: "token123",
	})
	require.NoError(t, err)

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	_, err = client.Get(ctx, "/test")
	assert.Error(t, err)
	// Context cancellation could result in different error messages
	assert.True(t, strings.Contains(err.Error(), "context deadline exceeded") ||
		strings.Contains(err.Error(), "context canceled"))
}

func TestParseAPIError(t *testing.T) {
	tests := []struct {
		name       string
		statusCode int
		body       string
		wantErr    string
	}{
		{
			name:       "JSON error with errorMessages",
			statusCode: 404,
			body:       `{"errorMessages": ["Project not found"]}`,
			wantErr:    "Jira API error (status 404): Project not found",
		},
		{
			name:       "JSON error with message",
			statusCode: 400,
			body:       `{"message": "Bad request"}`,
			wantErr:    "Jira API error (status 400): Bad request",
		},
		{
			name:       "Non-JSON error",
			statusCode: 500,
			body:       "Internal Server Error",
			wantErr:    "Jira API error (status 500): Internal Server Error",
		},
		{
			name:       "Empty body",
			statusCode: 503,
			body:       "",
			wantErr:    "Jira API error (status 503)",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp := &http.Response{
				StatusCode: tt.statusCode,
				Body:       &mockReadCloser{strings.NewReader(tt.body)},
			}

			err := jira.ParseAPIError(resp)
			assert.Error(t, err)
			assert.Equal(t, tt.wantErr, err.Error())

			var apiErr *jira.APIError
			assert.ErrorAs(t, err, &apiErr)
			assert.Equal(t, tt.statusCode, apiErr.StatusCode)
		})
	}
}

func TestCheckResponse(t *testing.T) {
	tests := []struct {
		name       string
		statusCode int
		wantErr    bool
	}{
		{
			name:       "200 OK",
			statusCode: 200,
			wantErr:    false,
		},
		{
			name:       "201 Created",
			statusCode: 201,
			wantErr:    false,
		},
		{
			name:       "299 Success",
			statusCode: 299,
			wantErr:    false,
		},
		{
			name:       "400 Bad Request",
			statusCode: 400,
			wantErr:    true,
		},
		{
			name:       "404 Not Found",
			statusCode: 404,
			wantErr:    true,
		},
		{
			name:       "500 Internal Server Error",
			statusCode: 500,
			wantErr:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp := &http.Response{
				StatusCode: tt.statusCode,
				Body:       &mockReadCloser{strings.NewReader(`{"errorMessages": ["Error"]}`)},
			}

			err := jira.CheckResponse(resp)
			if tt.wantErr {
				assert.Error(t, err)
				var apiErr *jira.APIError
				assert.ErrorAs(t, err, &apiErr)
				assert.Equal(t, tt.statusCode, apiErr.StatusCode)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestClient_Close(t *testing.T) {
	client, err := jira.NewClient(jira.ClientConfig{
		BaseURL:  "https://example.atlassian.net",
		Email:    "test@example.com",
		APIToken: "token123",
	})
	require.NoError(t, err)

	// This should not panic
	client.Close()
}

// mockReadCloser is a helper for creating mock HTTP response bodies
type mockReadCloser struct {
	*strings.Reader
}

func (m *mockReadCloser) Close() error {
	return nil
}
