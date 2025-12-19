package client

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	
	"github.com/kumarabd/policy-sdk-go/policy"
)

// MetaResponse represents the response from the /api/v1/meta or /api/v1/revisions/current endpoint.
type MetaResponse struct {
	TenantID string `json:"tenant_id"`
	Revision int64  `json:"revision"`
}

// RevisionClient is an optional interface for clients that support fetching the current revision.
// This allows the version provider to reuse the HTTP client infrastructure.
type RevisionClient interface {
	// GetCurrentRevision retrieves the current policy revision for the given tenant.
	GetCurrentRevision(ctx context.Context, tenant string) (int64, error)
}

// GetCurrentRevision retrieves the current policy revision for the given tenant.
// This method allows the HTTPClient to be used as a RevisionClient for version providers.
func (c *HTTPClient) GetCurrentRevision(ctx context.Context, tenant string) (int64, error) {
	if tenant == "" {
		reqID, _ := policy.RequestIDFromContext(ctx)
		return 0, NewApiError(400, "MISSING_TENANT", "tenant is required", reqID, nil)
	}
	
	// Build request URL
	url := c.cfg.BaseURL + "/api/v1/revisions/current"
	
	// Create request with context
	httpReq, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		reqID, _ := policy.RequestIDFromContext(ctx)
		return 0, NormalizeError(err, 0, reqID)
	}
	
	// Set headers
	httpReq.Header.Set("Accept", "application/json")
	httpReq.Header.Set(c.cfg.TenantHeader, tenant)
	httpReq.Header.Set("User-Agent", c.cfg.UserAgent)
	
	// Add request ID from context if present
	if reqID, ok := policy.RequestIDFromContext(ctx); ok {
		httpReq.Header.Set("X-Request-Id", reqID)
	}
	
	// Add static headers
	for k, v := range c.cfg.StaticHeaders {
		httpReq.Header.Set(k, v)
	}
	
	// Make request
	resp, err := c.hc.Do(httpReq)
	if err != nil {
		reqID, _ := policy.RequestIDFromContext(ctx)
		return 0, NormalizeError(err, 0, reqID)
	}
	defer resp.Body.Close()
	
	// Read response
	bodyBytes, err := io.ReadAll(io.LimitReader(resp.Body, c.cfg.MaxResponseBytes))
	if err != nil {
		reqID, _ := policy.RequestIDFromContext(ctx)
		return 0, NormalizeError(err, resp.StatusCode, reqID)
	}
	
	// Extract request ID from response headers
	reqID := resp.Header.Get("X-Request-Id")
	
	// Check status code
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		apiErr := c.parseErrorResponse(resp.StatusCode, bodyBytes, reqID)
		return 0, apiErr
	}
	
	// Parse response
	var metaResp MetaResponse
	if err := json.Unmarshal(bodyBytes, &metaResp); err != nil {
		return 0, NewApiError(resp.StatusCode, "INVALID_RESPONSE", "failed to parse response: "+err.Error(), reqID, nil)
	}
	
	return metaResp.Revision, nil
}

