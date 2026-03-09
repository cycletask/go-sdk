package cycletask

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

const (
	defaultBaseURL    = "https://api.task-cycle.com/api"
	defaultTimeout    = 30 * time.Second
	defaultMaxRetries = 3
	userAgent         = "cycletask-go/1.0.0"
)

// httpClient is the internal HTTP transport layer with retry logic.
type httpClient struct {
	baseURL    string
	apiKey     string
	httpClient *http.Client
	maxRetries int
}

// newHTTPClient creates an httpClient with the given configuration.
func newHTTPClient(apiKey string, opts *options) *httpClient {
	hc := opts.httpClient
	if hc == nil {
		hc = &http.Client{Timeout: opts.timeout}
	}
	return &httpClient{
		baseURL:    opts.baseURL,
		apiKey:     apiKey,
		httpClient: hc,
		maxRetries: opts.maxRetries,
	}
}

// request executes an HTTP request with automatic retry on 429 and 5xx responses.
// The result is decoded from JSON into dest (if dest is non-nil).
func (c *httpClient) request(ctx context.Context, method, path string, query url.Values, body interface{}, dest interface{}, auth bool) error {
	var bodyReader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("cycletask: failed to marshal request body: %w", err)
		}
		bodyReader = bytes.NewReader(b)
	}

	fullURL := c.baseURL + path
	if len(query) > 0 {
		fullURL += "?" + query.Encode()
	}

	var lastErr error
	for attempt := 0; attempt <= c.maxRetries; attempt++ {
		// Reset body reader for retries.
		if body != nil {
			b, _ := json.Marshal(body)
			bodyReader = bytes.NewReader(b)
		}

		req, err := http.NewRequestWithContext(ctx, method, fullURL, bodyReader)
		if err != nil {
			return fmt.Errorf("cycletask: failed to create request: %w", err)
		}

		req.Header.Set("User-Agent", userAgent)
		req.Header.Set("Accept", "application/json")
		if body != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		if auth && c.apiKey != "" {
			req.Header.Set("Authorization", "Bearer "+c.apiKey)
		}

		resp, err := c.httpClient.Do(req)
		if err != nil {
			// Network errors are retryable.
			lastErr = fmt.Errorf("cycletask: request failed: %w", err)
			if attempt < c.maxRetries {
				if sleepErr := c.backoff(ctx, attempt); sleepErr != nil {
					return sleepErr
				}
				continue
			}
			return lastErr
		}

		respBody, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			return fmt.Errorf("cycletask: failed to read response body: %w", err)
		}

		// Success.
		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			if dest != nil && len(respBody) > 0 {
				if err := json.Unmarshal(respBody, dest); err != nil {
					return fmt.Errorf("cycletask: failed to decode response: %w", err)
				}
			}
			return nil
		}

		// Parse error response.
		apiErr := &Error{StatusCode: resp.StatusCode}
		if len(respBody) > 0 {
			// Try to parse structured error.
			_ = json.Unmarshal(respBody, apiErr)
		}
		if apiErr.Message == "" {
			apiErr.Message = http.StatusText(resp.StatusCode)
		}
		lastErr = apiErr

		// Retry on 429 (rate limit) and 5xx (server errors).
		if (resp.StatusCode == 429 || resp.StatusCode >= 500) && attempt < c.maxRetries {
			wait := c.retryDelay(resp, attempt)
			if sleepErr := sleepWithContext(ctx, wait); sleepErr != nil {
				return sleepErr
			}
			continue
		}

		return apiErr
	}

	return lastErr
}

// get performs a GET request.
func (c *httpClient) get(ctx context.Context, path string, query url.Values, dest interface{}, auth bool) error {
	return c.request(ctx, http.MethodGet, path, query, nil, dest, auth)
}

// post performs a POST request.
func (c *httpClient) post(ctx context.Context, path string, body interface{}, dest interface{}) error {
	return c.request(ctx, http.MethodPost, path, nil, body, dest, true)
}

// put performs a PUT request.
func (c *httpClient) put(ctx context.Context, path string, body interface{}, dest interface{}) error {
	return c.request(ctx, http.MethodPut, path, nil, body, dest, true)
}

// del performs a DELETE request.
func (c *httpClient) del(ctx context.Context, path string, dest interface{}) error {
	return c.request(ctx, http.MethodDelete, path, nil, nil, dest, true)
}

// retryDelay determines how long to wait before the next retry attempt.
// It checks the Retry-After header first, then falls back to exponential backoff.
func (c *httpClient) retryDelay(resp *http.Response, attempt int) time.Duration {
	if ra := resp.Header.Get("Retry-After"); ra != "" {
		if seconds, err := strconv.Atoi(ra); err == nil {
			return time.Duration(seconds) * time.Second
		}
	}
	return c.exponentialBackoff(attempt)
}

// backoff sleeps with exponential backoff, respecting context cancellation.
func (c *httpClient) backoff(ctx context.Context, attempt int) error {
	return sleepWithContext(ctx, c.exponentialBackoff(attempt))
}

// exponentialBackoff returns the duration for the given attempt (0-indexed).
// Base delay is 500ms, doubling each attempt: 500ms, 1s, 2s, ...
func (c *httpClient) exponentialBackoff(attempt int) time.Duration {
	delay := time.Duration(500*math.Pow(2, float64(attempt))) * time.Millisecond
	if delay > 30*time.Second {
		delay = 30 * time.Second
	}
	return delay
}

// sleepWithContext pauses for d, returning early if ctx is cancelled.
func sleepWithContext(ctx context.Context, d time.Duration) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(d):
		return nil
	}
}
