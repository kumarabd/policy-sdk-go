package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/kumarabd/policy-sdk-go/policy"
)

const (
	// DefaultSubjectAgent is the default Subject-Agent header value
	DefaultSubjectAgent = "pep-sdk/1.0.0"

	// DefaultMaxResponseBytes is the default maximum response size (2MB)
	DefaultMaxResponseBytes = 2 * 1024 * 1024
)

// HTTPClientConfig holds configuration for the HTTP PDP client.
type HTTPClientConfig struct {
	// BaseURL is the base URL of the PDP server (e.g., "http://localhost:8500")
	BaseURL string

	// EvaluatePath is the API endpoint path for policy evaluation
	// Default: "/v1/evaluate" (UI canonical) or "/api/v1/evaluate" for current server
	EvaluatePath string

	// Timeout is the HTTP request timeout (default: 10s)
	Timeout time.Duration

	// StaticHeaders are headers to include in every request (e.g., Authorization)
	StaticHeaders map[string]string

	// TenantHeader is the header name for the tenant ID (default: "X-Tenant-Id")
	TenantHeader string

	// SubjectAgent is the Subject-Agent header value (default: "pep-sdk/1.0.0")
	SubjectAgent string

	// MaxResponseBytes is the maximum size of response body to read (default: 2MB)
	MaxResponseBytes int64
}

// HTTPClient implements PDPClient by making HTTP requests to the PDP.
type HTTPClient struct {
	cfg HTTPClientConfig
	hc  *http.Client
}

// NewHTTPClient creates a new HTTP PDP client with the given configuration.
// Sets sane defaults for EvaluatePath, Timeout, TenantHeader, SubjectAgent, and MaxResponseBytes.
func NewHTTPClient(cfg HTTPClientConfig) *HTTPClient {
	if cfg.EvaluatePath == "" {
		cfg.EvaluatePath = "/v1/evaluate"
	}
	if cfg.Timeout == 0 {
		cfg.Timeout = 10 * time.Second
	}
	if cfg.TenantHeader == "" {
		cfg.TenantHeader = "X-Tenant-Id"
	}
	if cfg.SubjectAgent == "" {
		cfg.SubjectAgent = DefaultSubjectAgent
	}
	if cfg.MaxResponseBytes == 0 {
		cfg.MaxResponseBytes = DefaultMaxResponseBytes
	}

	return &HTTPClient{
		cfg: cfg,
		hc: &http.Client{
			Timeout: cfg.Timeout,
		},
	}
}

// Evaluate sends a policy request to the PDP and returns the policy response.
func (c *HTTPClient) Evaluate(ctx context.Context, req policy.PolicyRequest) (policy.PolicyResponse, error) {
	// Resolve tenant
	// Note: PolicyRequest doesn't have a Tenant field, so we check context
	// In a real implementation, tenant might come from req.Context or be passed separately
	tenant := ""
	if req.Context != nil {
		if t, ok := req.Context["tenant"].(string); ok {
			tenant = t
		}
	}
	if tenant == "" {
		if t, ok := policy.TenantFromContext(ctx); ok {
			tenant = t
		}
	}
	if tenant == "" {
		reqID, _ := policy.RequestIDFromContext(ctx)
		return policy.PolicyResponse{}, NewApiError(400, "MISSING_TENANT", "tenant is required", reqID, nil)
	}

	// Build JSON body
	bodyBytes, err := json.Marshal(req)
	if err != nil {
		reqID, _ := policy.RequestIDFromContext(ctx)
		return policy.PolicyResponse{}, NewApiError(0, "INVALID_REQUEST", "failed to marshal request: "+err.Error(), reqID, nil)
	}

	// Build request URL
	url := c.cfg.BaseURL + c.cfg.EvaluatePath

	// Create request with context
	httpReq, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(bodyBytes))
	if err != nil {
		reqID, _ := policy.RequestIDFromContext(ctx)
		return policy.PolicyResponse{}, NormalizeError(err, 0, reqID)
	}

	// Set headers
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "application/json")
	httpReq.Header.Set(c.cfg.TenantHeader, tenant)
	httpReq.Header.Set("Subject-Agent", c.cfg.SubjectAgent)

	// Add request ID from context if present
	if reqID, ok := policy.RequestIDFromContext(ctx); ok {
		httpReq.Header.Set("X-Request-Id", reqID)
	}

	// Add static headers
	for k, v := range c.cfg.StaticHeaders {
		httpReq.Header.Set(k, v)
	}

	// Enforce timeout: if context has no deadline, add one
	if _, hasDeadline := ctx.Deadline(); !hasDeadline {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, c.cfg.Timeout)
		defer cancel()
		httpReq = httpReq.WithContext(ctx)
	}

	// Make request
	resp, err := c.hc.Do(httpReq)
	if err != nil {
		reqID, _ := policy.RequestIDFromContext(ctx)
		return policy.PolicyResponse{}, NormalizeError(err, 0, reqID)
	}
	defer resp.Body.Close()

	// Read response with size limit
	limitedReader := io.LimitReader(resp.Body, c.cfg.MaxResponseBytes)
	bodyBytes, err = io.ReadAll(limitedReader)
	if err != nil {
		reqID, _ := policy.RequestIDFromContext(ctx)
		return policy.PolicyResponse{}, NormalizeError(err, resp.StatusCode, reqID)
	}

	// Extract request ID from response headers
	reqID := resp.Header.Get("X-Request-Id")

	// Parse response
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		// Success - decode PolicyResponse
		var policyResp policy.PolicyResponse
		if err := json.Unmarshal(bodyBytes, &policyResp); err != nil {
			return policy.PolicyResponse{}, NewApiError(resp.StatusCode, "INVALID_RESPONSE", "failed to parse response: "+err.Error(), reqID, nil)
		}
		return policyResp, nil
	}

	// Error response - try to parse error body
	apiErr := c.parseErrorResponse(resp.StatusCode, bodyBytes, reqID)
	return policy.PolicyResponse{}, apiErr
}

// parseErrorResponse attempts to parse an error response body.
// Tries two formats:
// 1. { "code": "...", "message": "...", "requestId": "...", "details": {...} }
// 2. { "error": { "code": "...", "message": "...", "requestId":"...", "details": {...} } }
func (c *HTTPClient) parseErrorResponse(statusCode int, body []byte, requestID string) *ApiError {
	// Try format 1: direct error object
	var err1 struct {
		Code      string         `json:"code"`
		Message   string         `json:"message"`
		RequestID string         `json:"requestId"`
		Details   map[string]any `json:"details"`
	}
	if err := json.Unmarshal(body, &err1); err == nil && err1.Code != "" {
		if err1.RequestID != "" {
			requestID = err1.RequestID
		}
		return NewApiError(statusCode, err1.Code, err1.Message, requestID, err1.Details)
	}

	// Try format 2: nested error object
	var err2 struct {
		Error struct {
			Code      string         `json:"code"`
			Message   string         `json:"message"`
			RequestID string         `json:"requestId"`
			Details   map[string]any `json:"details"`
		} `json:"error"`
	}
	if err := json.Unmarshal(body, &err2); err == nil && err2.Error.Code != "" {
		if err2.Error.RequestID != "" {
			requestID = err2.Error.RequestID
		}
		return NewApiError(statusCode, err2.Error.Code, err2.Error.Message, requestID, err2.Error.Details)
	}

	// Failed to parse - create generic error
	message := fmt.Sprintf("HTTP %d: %s", statusCode, http.StatusText(statusCode))
	if len(body) > 0 {
		// Include first 200 chars of body in message
		bodyStr := string(body)
		if len(bodyStr) > 200 {
			bodyStr = bodyStr[:200] + "..."
		}
		message += " - " + bodyStr
	}
	return NewApiError(statusCode, "HTTP_ERROR", message, requestID, nil)
}
