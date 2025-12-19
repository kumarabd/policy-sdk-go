package version

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
	
	"github.com/kumarabd/policy-sdk-go/policy"
)

// HTTPProviderConfig holds configuration for the HTTP version provider.
type HTTPProviderConfig struct {
	// BaseURL is the base URL of the PDP server (e.g., "http://localhost:8500")
	BaseURL string
	
	// Path is the API endpoint path (default: "/api/v1/revisions/current")
	Path string
	
	// Timeout is the HTTP request timeout (default: 5s)
	Timeout time.Duration
	
	// StaticHeaders are headers to include in every request (e.g., Authorization)
	StaticHeaders map[string]string
	
	// TenantHeader is the header name for the tenant ID (default: "X-Tenant-Id")
	TenantHeader string
	
	// ParseMode determines how to parse the response:
	// "revision_current" - expects { "tenant_id": "...", "revision": <number> }
	// "meta" - expects { "tenant_id": "...", "revision": <number>, ... }
	// (default: "revision_current")
	ParseMode string
}

// HTTPProvider implements VersionProvider by making HTTP requests to the PDP.
type HTTPProvider struct {
	cfg    HTTPProviderConfig
	client *http.Client
}

// NewHTTPProvider creates a new HTTP version provider with the given configuration.
// Sets sane defaults for Path, Timeout, TenantHeader, and ParseMode if not provided.
func NewHTTPProvider(cfg HTTPProviderConfig) *HTTPProvider {
	if cfg.Path == "" {
		cfg.Path = "/api/v1/revisions/current"
	}
	if cfg.Timeout == 0 {
		cfg.Timeout = 5 * time.Second
	}
	if cfg.TenantHeader == "" {
		cfg.TenantHeader = "X-Tenant-Id"
	}
	if cfg.ParseMode == "" {
		cfg.ParseMode = "revision_current"
	}
	
	return &HTTPProvider{
		cfg: cfg,
		client: &http.Client{
			Timeout: cfg.Timeout,
		},
	}
}

// Current retrieves the current policy version for the given tenant.
func (p *HTTPProvider) Current(ctx context.Context, tenant string) (string, error) {
	if tenant == "" {
		return "", ErrNoTenant
	}
	
	// Build request URL
	url := p.cfg.BaseURL + p.cfg.Path
	
	// Create request with context
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}
	
	// Set tenant header
	req.Header.Set(p.cfg.TenantHeader, tenant)
	
	// Set static headers
	for k, v := range p.cfg.StaticHeaders {
		req.Header.Set(k, v)
	}
	
	// Add request ID from context if present
	if reqID, ok := policy.RequestIDFromContext(ctx); ok {
		req.Header.Set("X-Request-Id", reqID)
	}
	
	// Make request
	resp, err := p.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	defer resp.Body.Close()
	
	// Check status code
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("%w: HTTP %d: %s", ErrUnavailable, resp.StatusCode, string(body))
	}
	
	// Read response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response: %w", err)
	}
	
	// Parse response based on ParseMode
	var version string
	switch p.cfg.ParseMode {
	case "revision_current":
		version, err = p.parseRevisionCurrent(body)
	case "meta":
		version, err = p.parseMeta(body)
	default:
		return "", fmt.Errorf("unknown parse mode: %s", p.cfg.ParseMode)
	}
	
	if err != nil {
		return "", fmt.Errorf("failed to parse response: %w", err)
	}
	
	return version, nil
}

// parseRevisionCurrent parses a response from /api/v1/revisions/current
// Expected format: { "tenant_id": "...", "revision": <number> }
func (p *HTTPProvider) parseRevisionCurrent(body []byte) (string, error) {
	var resp struct {
		TenantID string `json:"tenant_id"`
		Revision int64  `json:"revision"`
	}
	
	if err := json.Unmarshal(body, &resp); err != nil {
		return "", err
	}
	
	return fmt.Sprintf("rev:%d", resp.Revision), nil
}

// parseMeta parses a response from /api/v1/meta
// Expected format: { "tenant_id": "...", "revision": <number>, ... }
func (p *HTTPProvider) parseMeta(body []byte) (string, error) {
	var resp struct {
		TenantID string `json:"tenant_id"`
		Revision int64  `json:"revision"`
	}
	
	if err := json.Unmarshal(body, &resp); err != nil {
		return "", err
	}
	
	return fmt.Sprintf("rev:%d", resp.Revision), nil
}

