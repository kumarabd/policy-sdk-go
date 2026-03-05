package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"github.com/kumarabd/policy-sdk-go/policy"
)

// HTTPControlPlaneConfig holds configuration for the HTTP control plane client.
type HTTPControlPlaneConfig struct {
	// BaseURL is the base URL of the control plane API (e.g., "http://localhost:8501")
	BaseURL string

	// Timeout is the HTTP request timeout (default: 30s)
	Timeout time.Duration

	// StaticHeaders are headers to include in every request (e.g., Authorization)
	StaticHeaders map[string]string

	// TenantHeader is the header name for the tenant ID (default: "X-Tenant-Id")
	TenantHeader string

	// MaxResponseBytes is the maximum size of response body to read (default: 10MB)
	MaxResponseBytes int64
}

// HTTPControlPlaneClient implements ControlPlaneClient by making HTTP requests.
type HTTPControlPlaneClient struct {
	cfg HTTPControlPlaneConfig
	hc  *http.Client
}

// NewHTTPControlPlaneClient creates a new HTTP control plane client.
func NewHTTPControlPlaneClient(cfg HTTPControlPlaneConfig) *HTTPControlPlaneClient {
	if cfg.Timeout == 0 {
		cfg.Timeout = 30 * time.Second
	}
	if cfg.TenantHeader == "" {
		cfg.TenantHeader = "X-Tenant-Id"
	}
	if cfg.MaxResponseBytes == 0 {
		cfg.MaxResponseBytes = 10 * 1024 * 1024 // 10MB
	}

	return &HTTPControlPlaneClient{
		cfg: cfg,
		hc: &http.Client{
			Timeout: cfg.Timeout,
		},
	}
}

// makeRequest is a helper to make HTTP requests with proper headers and error handling.
func (c *HTTPControlPlaneClient) makeRequest(ctx context.Context, method, path string, body interface{}) (*http.Response, error) {
	reqURL := c.cfg.BaseURL + path

	var reqBody io.Reader
	if body != nil {
		jsonData, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal request body: %w", err)
		}
		reqBody = bytes.NewReader(jsonData)
	}

	req, err := http.NewRequestWithContext(ctx, method, reqURL, reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	// Add tenant header from context
	if tenant, ok := policy.TenantFromContext(ctx); ok {
		req.Header.Set(c.cfg.TenantHeader, tenant)
	}

	// Add static headers
	for k, v := range c.cfg.StaticHeaders {
		req.Header.Set(k, v)
	}

	resp, err := c.hc.Do(req)
	if err != nil {
		return nil, NewApiError(0, "NETWORK_ERROR", fmt.Sprintf("request failed: %v", err), "", nil)
	}

	// Check response size
	if resp.ContentLength > c.cfg.MaxResponseBytes {
		resp.Body.Close()
		return nil, NewApiError(resp.StatusCode, "RESPONSE_TOO_LARGE", "response exceeds maximum size", "", nil)
	}

	return resp, nil
}

// parseErrorResponse attempts to parse an error response from the API.
func (c *HTTPControlPlaneClient) parseErrorResponse(resp *http.Response) error {
	bodyBytes, _ := io.ReadAll(io.LimitReader(resp.Body, c.cfg.MaxResponseBytes))
	resp.Body.Close()

	var apiErr struct {
		Error struct {
			Code    string                 `json:"code"`
			Message string                 `json:"message"`
			Details map[string]interface{} `json:"details,omitempty"`
		} `json:"error"`
	}

	if err := json.Unmarshal(bodyBytes, &apiErr); err == nil && apiErr.Error.Code != "" {
		return NewApiError(resp.StatusCode, apiErr.Error.Code, apiErr.Error.Message, "", apiErr.Error.Details)
	}

	// Fallback to generic error
	return NewApiError(resp.StatusCode, "API_ERROR", string(bodyBytes), "", nil)
}

// Subjects

func (c *HTTPControlPlaneClient) CreateSubject(ctx context.Context, req CreateSubjectRequest) (SubjectResponse, error) {
	resp, err := c.makeRequest(ctx, "POST", "/api/v1/subjects", req)
	if err != nil {
		return SubjectResponse{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		return SubjectResponse{}, c.parseErrorResponse(resp)
	}

	var result SubjectResponse
	if err := json.NewDecoder(io.LimitReader(resp.Body, c.cfg.MaxResponseBytes)).Decode(&result); err != nil {
		return SubjectResponse{}, fmt.Errorf("failed to decode response: %w", err)
	}

	return result, nil
}

func (c *HTTPControlPlaneClient) GetSubject(ctx context.Context, id string) (SubjectResponse, error) {
	resp, err := c.makeRequest(ctx, "GET", fmt.Sprintf("/api/v1/subjects/%s", id), nil)
	if err != nil {
		return SubjectResponse{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return SubjectResponse{}, c.parseErrorResponse(resp)
	}

	var result SubjectResponse
	if err := json.NewDecoder(io.LimitReader(resp.Body, c.cfg.MaxResponseBytes)).Decode(&result); err != nil {
		return SubjectResponse{}, fmt.Errorf("failed to decode response: %w", err)
	}

	return result, nil
}

func (c *HTTPControlPlaneClient) ListSubjects(ctx context.Context, query string) (ListSubjectsResponse, error) {
	path := "/api/v1/subjects"
	if query != "" {
		path += "?query=" + url.QueryEscape(query)
	}

	resp, err := c.makeRequest(ctx, "GET", path, nil)
	if err != nil {
		return ListSubjectsResponse{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return ListSubjectsResponse{}, c.parseErrorResponse(resp)
	}

	var result ListSubjectsResponse
	if err := json.NewDecoder(io.LimitReader(resp.Body, c.cfg.MaxResponseBytes)).Decode(&result); err != nil {
		return ListSubjectsResponse{}, fmt.Errorf("failed to decode response: %w", err)
	}

	return result, nil
}

func (c *HTTPControlPlaneClient) UpdateSubject(ctx context.Context, id string, req UpdateSubjectRequest) (SubjectResponse, error) {
	resp, err := c.makeRequest(ctx, "PATCH", fmt.Sprintf("/api/v1/subjects/%s", id), req)
	if err != nil {
		return SubjectResponse{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return SubjectResponse{}, c.parseErrorResponse(resp)
	}

	var result SubjectResponse
	if err := json.NewDecoder(io.LimitReader(resp.Body, c.cfg.MaxResponseBytes)).Decode(&result); err != nil {
		return SubjectResponse{}, fmt.Errorf("failed to decode response: %w", err)
	}

	return result, nil
}

func (c *HTTPControlPlaneClient) DeleteSubject(ctx context.Context, id string) error {
	resp, err := c.makeRequest(ctx, "DELETE", fmt.Sprintf("/api/v1/subjects/%s", id), nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNoContent {
		return c.parseErrorResponse(resp)
	}

	return nil
}

// Objects

func (c *HTTPControlPlaneClient) CreateObject(ctx context.Context, req CreateObjectRequest) (ObjectResponse, error) {
	resp, err := c.makeRequest(ctx, "POST", "/api/v1/objects", req)
	if err != nil {
		return ObjectResponse{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		return ObjectResponse{}, c.parseErrorResponse(resp)
	}

	var result ObjectResponse
	if err := json.NewDecoder(io.LimitReader(resp.Body, c.cfg.MaxResponseBytes)).Decode(&result); err != nil {
		return ObjectResponse{}, fmt.Errorf("failed to decode response: %w", err)
	}

	return result, nil
}

func (c *HTTPControlPlaneClient) GetObject(ctx context.Context, id string) (ObjectResponse, error) {
	resp, err := c.makeRequest(ctx, "GET", fmt.Sprintf("/api/v1/objects/%s", id), nil)
	if err != nil {
		return ObjectResponse{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return ObjectResponse{}, c.parseErrorResponse(resp)
	}

	var result ObjectResponse
	if err := json.NewDecoder(io.LimitReader(resp.Body, c.cfg.MaxResponseBytes)).Decode(&result); err != nil {
		return ObjectResponse{}, fmt.Errorf("failed to decode response: %w", err)
	}

	return result, nil
}

func (c *HTTPControlPlaneClient) ListObjects(ctx context.Context, query string) (ListObjectsResponse, error) {
	path := "/api/v1/objects"
	if query != "" {
		path += "?query=" + url.QueryEscape(query)
	}

	resp, err := c.makeRequest(ctx, "GET", path, nil)
	if err != nil {
		return ListObjectsResponse{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return ListObjectsResponse{}, c.parseErrorResponse(resp)
	}

	var result ListObjectsResponse
	if err := json.NewDecoder(io.LimitReader(resp.Body, c.cfg.MaxResponseBytes)).Decode(&result); err != nil {
		return ListObjectsResponse{}, fmt.Errorf("failed to decode response: %w", err)
	}

	return result, nil
}

func (c *HTTPControlPlaneClient) UpdateObject(ctx context.Context, id string, req UpdateObjectRequest) (ObjectResponse, error) {
	resp, err := c.makeRequest(ctx, "PATCH", fmt.Sprintf("/api/v1/objects/%s", id), req)
	if err != nil {
		return ObjectResponse{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return ObjectResponse{}, c.parseErrorResponse(resp)
	}

	var result ObjectResponse
	if err := json.NewDecoder(io.LimitReader(resp.Body, c.cfg.MaxResponseBytes)).Decode(&result); err != nil {
		return ObjectResponse{}, fmt.Errorf("failed to decode response: %w", err)
	}

	return result, nil
}

func (c *HTTPControlPlaneClient) DeleteObject(ctx context.Context, id string) error {
	resp, err := c.makeRequest(ctx, "DELETE", fmt.Sprintf("/api/v1/objects/%s", id), nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNoContent {
		return c.parseErrorResponse(resp)
	}

	return nil
}

// Subject Attributes

func (c *HTTPControlPlaneClient) CreateSubjectAttribute(ctx context.Context, req CreateSubjectAttributeRequest) (SubjectAttributeResponse, error) {
	resp, err := c.makeRequest(ctx, "POST", "/api/v1/subject-attributes", req)
	if err != nil {
		return SubjectAttributeResponse{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		return SubjectAttributeResponse{}, c.parseErrorResponse(resp)
	}

	var result SubjectAttributeResponse
	if err := json.NewDecoder(io.LimitReader(resp.Body, c.cfg.MaxResponseBytes)).Decode(&result); err != nil {
		return SubjectAttributeResponse{}, fmt.Errorf("failed to decode response: %w", err)
	}

	return result, nil
}

func (c *HTTPControlPlaneClient) GetSubjectAttribute(ctx context.Context, id string) (SubjectAttributeResponse, error) {
	resp, err := c.makeRequest(ctx, "GET", fmt.Sprintf("/api/v1/subject-attributes/%s", id), nil)
	if err != nil {
		return SubjectAttributeResponse{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return SubjectAttributeResponse{}, c.parseErrorResponse(resp)
	}

	var result SubjectAttributeResponse
	if err := json.NewDecoder(io.LimitReader(resp.Body, c.cfg.MaxResponseBytes)).Decode(&result); err != nil {
		return SubjectAttributeResponse{}, fmt.Errorf("failed to decode response: %w", err)
	}

	return result, nil
}

func (c *HTTPControlPlaneClient) ListSubjectAttributes(ctx context.Context, query string) (ListSubjectAttributesResponse, error) {
	path := "/api/v1/subject-attributes"
	if query != "" {
		path += "?query=" + url.QueryEscape(query)
	}

	resp, err := c.makeRequest(ctx, "GET", path, nil)
	if err != nil {
		return ListSubjectAttributesResponse{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return ListSubjectAttributesResponse{}, c.parseErrorResponse(resp)
	}

	var result ListSubjectAttributesResponse
	if err := json.NewDecoder(io.LimitReader(resp.Body, c.cfg.MaxResponseBytes)).Decode(&result); err != nil {
		return ListSubjectAttributesResponse{}, fmt.Errorf("failed to decode response: %w", err)
	}

	return result, nil
}

func (c *HTTPControlPlaneClient) UpdateSubjectAttribute(ctx context.Context, id string, req UpdateSubjectAttributeRequest) (SubjectAttributeResponse, error) {
	resp, err := c.makeRequest(ctx, "PATCH", fmt.Sprintf("/api/v1/subject-attributes/%s", id), req)
	if err != nil {
		return SubjectAttributeResponse{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return SubjectAttributeResponse{}, c.parseErrorResponse(resp)
	}

	var result SubjectAttributeResponse
	if err := json.NewDecoder(io.LimitReader(resp.Body, c.cfg.MaxResponseBytes)).Decode(&result); err != nil {
		return SubjectAttributeResponse{}, fmt.Errorf("failed to decode response: %w", err)
	}

	return result, nil
}

func (c *HTTPControlPlaneClient) DeleteSubjectAttribute(ctx context.Context, id string) error {
	resp, err := c.makeRequest(ctx, "DELETE", fmt.Sprintf("/api/v1/subject-attributes/%s", id), nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNoContent {
		return c.parseErrorResponse(resp)
	}

	return nil
}

// Object Attributes

func (c *HTTPControlPlaneClient) CreateObjectAttribute(ctx context.Context, req CreateObjectAttributeRequest) (ObjectAttributeResponse, error) {
	resp, err := c.makeRequest(ctx, "POST", "/api/v1/object-attributes", req)
	if err != nil {
		return ObjectAttributeResponse{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		return ObjectAttributeResponse{}, c.parseErrorResponse(resp)
	}

	var result ObjectAttributeResponse
	if err := json.NewDecoder(io.LimitReader(resp.Body, c.cfg.MaxResponseBytes)).Decode(&result); err != nil {
		return ObjectAttributeResponse{}, fmt.Errorf("failed to decode response: %w", err)
	}

	return result, nil
}

func (c *HTTPControlPlaneClient) GetObjectAttribute(ctx context.Context, id string) (ObjectAttributeResponse, error) {
	resp, err := c.makeRequest(ctx, "GET", fmt.Sprintf("/api/v1/object-attributes/%s", id), nil)
	if err != nil {
		return ObjectAttributeResponse{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return ObjectAttributeResponse{}, c.parseErrorResponse(resp)
	}

	var result ObjectAttributeResponse
	if err := json.NewDecoder(io.LimitReader(resp.Body, c.cfg.MaxResponseBytes)).Decode(&result); err != nil {
		return ObjectAttributeResponse{}, fmt.Errorf("failed to decode response: %w", err)
	}

	return result, nil
}

func (c *HTTPControlPlaneClient) ListObjectAttributes(ctx context.Context, query string) (ListObjectAttributesResponse, error) {
	path := "/api/v1/object-attributes"
	if query != "" {
		path += "?query=" + url.QueryEscape(query)
	}

	resp, err := c.makeRequest(ctx, "GET", path, nil)
	if err != nil {
		return ListObjectAttributesResponse{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return ListObjectAttributesResponse{}, c.parseErrorResponse(resp)
	}

	var result ListObjectAttributesResponse
	if err := json.NewDecoder(io.LimitReader(resp.Body, c.cfg.MaxResponseBytes)).Decode(&result); err != nil {
		return ListObjectAttributesResponse{}, fmt.Errorf("failed to decode response: %w", err)
	}

	return result, nil
}

func (c *HTTPControlPlaneClient) UpdateObjectAttribute(ctx context.Context, id string, req UpdateObjectAttributeRequest) (ObjectAttributeResponse, error) {
	resp, err := c.makeRequest(ctx, "PATCH", fmt.Sprintf("/api/v1/object-attributes/%s", id), req)
	if err != nil {
		return ObjectAttributeResponse{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return ObjectAttributeResponse{}, c.parseErrorResponse(resp)
	}

	var result ObjectAttributeResponse
	if err := json.NewDecoder(io.LimitReader(resp.Body, c.cfg.MaxResponseBytes)).Decode(&result); err != nil {
		return ObjectAttributeResponse{}, fmt.Errorf("failed to decode response: %w", err)
	}

	return result, nil
}

func (c *HTTPControlPlaneClient) DeleteObjectAttribute(ctx context.Context, id string) error {
	resp, err := c.makeRequest(ctx, "DELETE", fmt.Sprintf("/api/v1/object-attributes/%s", id), nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNoContent {
		return c.parseErrorResponse(resp)
	}

	return nil
}

// Rules

func (c *HTTPControlPlaneClient) CreateRule(ctx context.Context, req CreateRuleRequest) (RuleResponse, error) {
	resp, err := c.makeRequest(ctx, "POST", "/api/v1/rules", req)
	if err != nil {
		return RuleResponse{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		return RuleResponse{}, c.parseErrorResponse(resp)
	}

	var result RuleResponse
	if err := json.NewDecoder(io.LimitReader(resp.Body, c.cfg.MaxResponseBytes)).Decode(&result); err != nil {
		return RuleResponse{}, fmt.Errorf("failed to decode response: %w", err)
	}

	return result, nil
}

func (c *HTTPControlPlaneClient) GetRule(ctx context.Context, id string) (RuleResponse, error) {
	resp, err := c.makeRequest(ctx, "GET", fmt.Sprintf("/api/v1/rules/%s", id), nil)
	if err != nil {
		return RuleResponse{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return RuleResponse{}, c.parseErrorResponse(resp)
	}

	var result RuleResponse
	if err := json.NewDecoder(io.LimitReader(resp.Body, c.cfg.MaxResponseBytes)).Decode(&result); err != nil {
		return RuleResponse{}, fmt.Errorf("failed to decode response: %w", err)
	}

	return result, nil
}

func (c *HTTPControlPlaneClient) ListRules(ctx context.Context, filters RuleFilters) (ListRulesResponse, error) {
	path := "/api/v1/rules"
	values := url.Values{}
	if filters.SubjectScopeID != "" {
		values.Set("subject_scope_id", filters.SubjectScopeID)
	}
	if filters.ObjectScopeID != "" {
		values.Set("object_scope_id", filters.ObjectScopeID)
	}
	if len(values) > 0 {
		path += "?" + values.Encode()
	}

	resp, err := c.makeRequest(ctx, "GET", path, nil)
	if err != nil {
		return ListRulesResponse{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return ListRulesResponse{}, c.parseErrorResponse(resp)
	}

	var result ListRulesResponse
	if err := json.NewDecoder(io.LimitReader(resp.Body, c.cfg.MaxResponseBytes)).Decode(&result); err != nil {
		return ListRulesResponse{}, fmt.Errorf("failed to decode response: %w", err)
	}

	return result, nil
}

func (c *HTTPControlPlaneClient) UpdateRule(ctx context.Context, id string, req UpdateRuleRequest) (RuleResponse, error) {
	resp, err := c.makeRequest(ctx, "PATCH", fmt.Sprintf("/api/v1/rules/%s", id), req)
	if err != nil {
		return RuleResponse{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return RuleResponse{}, c.parseErrorResponse(resp)
	}

	var result RuleResponse
	if err := json.NewDecoder(io.LimitReader(resp.Body, c.cfg.MaxResponseBytes)).Decode(&result); err != nil {
		return RuleResponse{}, fmt.Errorf("failed to decode response: %w", err)
	}

	return result, nil
}

func (c *HTTPControlPlaneClient) DeleteRule(ctx context.Context, id string) error {
	resp, err := c.makeRequest(ctx, "DELETE", fmt.Sprintf("/api/v1/rules/%s", id), nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNoContent {
		return c.parseErrorResponse(resp)
	}

	return nil
}

// Relationships

func (c *HTTPControlPlaneClient) CreateRelationship(ctx context.Context, req CreateRelationshipRequest) (RelationshipResponse, error) {
	resp, err := c.makeRequest(ctx, "POST", "/api/v1/relationships", req)
	if err != nil {
		return RelationshipResponse{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		return RelationshipResponse{}, c.parseErrorResponse(resp)
	}

	var result RelationshipResponse
	if err := json.NewDecoder(io.LimitReader(resp.Body, c.cfg.MaxResponseBytes)).Decode(&result); err != nil {
		return RelationshipResponse{}, fmt.Errorf("failed to decode response: %w", err)
	}

	return result, nil
}

func (c *HTTPControlPlaneClient) DeleteRelationship(ctx context.Context, req DeleteRelationshipRequest) error {
	resp, err := c.makeRequest(ctx, "DELETE", "/api/v1/relationships", req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNoContent {
		return c.parseErrorResponse(resp)
	}

	return nil
}

func (c *HTTPControlPlaneClient) ListRelationships(ctx context.Context, filters RelationshipFilters) (ListRelationshipsResponse, error) {
	path := "/api/v1/relationships"
	values := url.Values{}
	if filters.FromType != "" {
		values.Set("from_type", filters.FromType)
	}
	if filters.FromID != "" {
		values.Set("from_id", filters.FromID)
	}
	if filters.ToType != "" {
		values.Set("to_type", filters.ToType)
	}
	if filters.ToID != "" {
		values.Set("to_id", filters.ToID)
	}
	if filters.Kind != "" {
		values.Set("kind", filters.Kind)
	}
	if len(values) > 0 {
		path += "?" + values.Encode()
	}

	resp, err := c.makeRequest(ctx, "GET", path, nil)
	if err != nil {
		return ListRelationshipsResponse{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return ListRelationshipsResponse{}, c.parseErrorResponse(resp)
	}

	var result ListRelationshipsResponse
	if err := json.NewDecoder(io.LimitReader(resp.Body, c.cfg.MaxResponseBytes)).Decode(&result); err != nil {
		return ListRelationshipsResponse{}, fmt.Errorf("failed to decode response: %w", err)
	}

	return result, nil
}

// Revisions

func (c *HTTPControlPlaneClient) GetCurrentRevision(ctx context.Context) (RevisionResponse, error) {
	resp, err := c.makeRequest(ctx, "GET", "/api/v1/revisions/current", nil)
	if err != nil {
		return RevisionResponse{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return RevisionResponse{}, c.parseErrorResponse(resp)
	}

	var result RevisionResponse
	if err := json.NewDecoder(io.LimitReader(resp.Body, c.cfg.MaxResponseBytes)).Decode(&result); err != nil {
		return RevisionResponse{}, fmt.Errorf("failed to decode response: %w", err)
	}

	return result, nil
}
