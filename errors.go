package cycletask

import "fmt"

// Error represents an API error response from CycleTask.
type Error struct {
	// StatusCode is the HTTP status code returned by the API.
	StatusCode int `json:"-"`
	// Code is the machine-readable error code from the API response body, if present.
	Code string `json:"code,omitempty"`
	// Message is the human-readable error description.
	Message string `json:"message,omitempty"`
	// RequestID is the request identifier for support reference, if returned.
	RequestID string `json:"requestId,omitempty"`
}

// Error implements the error interface.
func (e *Error) Error() string {
	if e.Code != "" {
		return fmt.Sprintf("cycletask: %d %s: %s", e.StatusCode, e.Code, e.Message)
	}
	return fmt.Sprintf("cycletask: %d: %s", e.StatusCode, e.Message)
}

// IsNotFound reports whether the error is a 404 Not Found.
func IsNotFound(err error) bool {
	if e, ok := err.(*Error); ok {
		return e.StatusCode == 404
	}
	return false
}

// IsRateLimited reports whether the error is a 429 Too Many Requests.
func IsRateLimited(err error) bool {
	if e, ok := err.(*Error); ok {
		return e.StatusCode == 429
	}
	return false
}

// IsUnauthorized reports whether the error is a 401 Unauthorized.
func IsUnauthorized(err error) bool {
	if e, ok := err.(*Error); ok {
		return e.StatusCode == 401
	}
	return false
}
