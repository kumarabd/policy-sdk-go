package runtime

import (
	"fmt"
)

// SDKError represents an error from the SDK runtime.
// It provides structured error information without leaking sensitive details.
type SDKError struct {
	// Code is a machine-readable error code (e.g., "MISSING_TENANT", "INVALID_REQUEST")
	Code string
	
	// Message is a human-readable error message
	Message string
	
	// Details contains additional error context (non-sensitive)
	Details map[string]any
}

// Error implements the error interface.
func (e *SDKError) Error() string {
	if e.Details != nil && len(e.Details) > 0 {
		return fmt.Sprintf("[%s] %s (details: %v)", e.Code, e.Message, e.Details)
	}
	return fmt.Sprintf("[%s] %s", e.Code, e.Message)
}

// BadRequest creates a new SDKError for bad request validation failures.
func BadRequest(code, msg string, details map[string]any) *SDKError {
	return &SDKError{
		Code:    code,
		Message: msg,
		Details: details,
	}
}

