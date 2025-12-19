package client

import (
	"fmt"
	"net"
	"net/url"
)

// ApiError represents an error returned by the PDP API.
// It normalizes errors from various sources (HTTP errors, network errors, etc.)
// into a consistent format with status code, error code, message, and metadata.
type ApiError struct {
	// StatusCode is the HTTP status code (0 for network errors)
	StatusCode int
	
	// Code is a machine-readable error code (e.g., "MISSING_TENANT", "UNAVAILABLE")
	Code string
	
	// Message is a human-readable error message
	Message string
	
	// RequestID is the request ID from the PDP response (if available)
	RequestID string
	
	// Details contains additional error context
	Details map[string]any
}

// Error implements the error interface.
func (e *ApiError) Error() string {
	if e.RequestID != "" {
		return fmt.Sprintf("[%s] %s (status: %d, requestId: %s)", e.Code, e.Message, e.StatusCode, e.RequestID)
	}
	return fmt.Sprintf("[%s] %s (status: %d)", e.Code, e.Message, e.StatusCode)
}

// NewApiError creates a new ApiError with the given parameters.
func NewApiError(status int, code, msg, requestID string, details map[string]any) *ApiError {
	return &ApiError{
		StatusCode: status,
		Code:       code,
		Message:    msg,
		RequestID:  requestID,
		Details:    details,
	}
}

// IsUnauthorized returns true if the error is a 401 Unauthorized error.
func IsUnauthorized(err error) bool {
	apiErr, ok := err.(*ApiError)
	return ok && apiErr.StatusCode == 401
}

// IsForbidden returns true if the error is a 403 Forbidden error.
func IsForbidden(err error) bool {
	apiErr, ok := err.(*ApiError)
	return ok && apiErr.StatusCode == 403
}

// IsNotFound returns true if the error is a 404 Not Found error.
func IsNotFound(err error) bool {
	apiErr, ok := err.(*ApiError)
	return ok && apiErr.StatusCode == 404
}

// IsRateLimited returns true if the error is a 429 Too Many Requests error.
func IsRateLimited(err error) bool {
	apiErr, ok := err.(*ApiError)
	return ok && apiErr.StatusCode == 429
}

// IsUnavailable returns true if the error indicates the service is unavailable
// (network errors, timeouts, or 5xx status codes).
func IsUnavailable(err error) bool {
	apiErr, ok := err.(*ApiError)
	if !ok {
		return false
	}
	
	// Network errors have status 0 or 503
	if apiErr.StatusCode == 0 || apiErr.StatusCode == 503 {
		return true
	}
	
	// 5xx server errors
	if apiErr.StatusCode >= 500 && apiErr.StatusCode < 600 {
		return true
	}
	
	return false
}

// NormalizeError converts various error types into ApiError.
// Network errors, timeouts, and URL errors are mapped to UNAVAILABLE.
func NormalizeError(err error, statusCode int, requestID string) *ApiError {
	// If it's already an ApiError, return as-is
	if apiErr, ok := err.(*ApiError); ok {
		return apiErr
	}
	
	// Network errors
	if netErr, ok := err.(net.Error); ok {
		if netErr.Timeout() {
			return NewApiError(503, "UNAVAILABLE", "request timeout: "+err.Error(), requestID, nil)
		}
		return NewApiError(503, "UNAVAILABLE", "network error: "+err.Error(), requestID, nil)
	}
	
	// URL errors
	if urlErr, ok := err.(*url.Error); ok {
		if urlErr.Timeout() {
			return NewApiError(503, "UNAVAILABLE", "request timeout: "+urlErr.Error(), requestID, nil)
		}
		return NewApiError(503, "UNAVAILABLE", "network error: "+urlErr.Error(), requestID, nil)
	}
	
	// If we have a status code, use it
	if statusCode > 0 {
		code := "HTTP_ERROR"
		message := err.Error()
		
		// Map common status codes to error codes
		switch statusCode {
		case 400:
			code = "BAD_REQUEST"
		case 401:
			code = "UNAUTHORIZED"
		case 403:
			code = "FORBIDDEN"
		case 404:
			code = "NOT_FOUND"
		case 429:
			code = "RATE_LIMITED"
		case 500, 502, 503, 504:
			code = "UNAVAILABLE"
		}
		
		return NewApiError(statusCode, code, message, requestID, nil)
	}
	
	// Unknown error
	return NewApiError(0, "UNAVAILABLE", err.Error(), requestID, nil)
}

