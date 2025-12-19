package runtime

import (
	"context"
	"fmt"
	"time"
	
	"github.com/kumarabd/policy-sdk-go/cache"
	"github.com/kumarabd/policy-sdk-go/client"
	"github.com/kumarabd/policy-sdk-go/config"
	"github.com/kumarabd/policy-sdk-go/decision"
	"github.com/kumarabd/policy-sdk-go/policy"
	"github.com/kumarabd/policy-sdk-go/runtime/version"
	"github.com/kumarabd/policy-sdk-go/telemetry"
)

// Option is a functional option for configuring the SDK.
type Option func(*SDK)

// WithVersionProvider sets the version provider for the SDK.
// If not provided, version provider will be nil (decisions will not be
// keyed by version until Decide is implemented in later steps).
func WithVersionProvider(v version.VersionProvider) Option {
	return func(s *SDK) {
		s.versionProvider = v
	}
}

// SDK is the runtime orchestrator for the PEP SDK.
// It coordinates between the PDP client, decision cache, and telemetry
// to provide a unified interface for policy enforcement.
//
// The SDK is designed to be:
// - Generic: not tied to Kubernetes or any specific platform
// - Composable: can be used by various PEP implementations (e.g., Kubernetes webhook)
// - Observable: provides telemetry hooks for monitoring and debugging
//
// This SDK does NOT:
// - Intercept network traffic directly
// - Implement Kubernetes-specific logic (that will be in a separate webhook PEP)
// - Act as a Policy Information Point (PIP) - it only calls the PDP
type SDK struct {
	cfg             config.SDKConfig
	pdp             client.PDPClient
	cache           cache.DecisionCache
	tel             telemetry.Telemetry
	versionProvider version.VersionProvider // Optional: used for version-keyed caching
}

// New creates a new SDK instance with the provided configuration and dependencies.
// Options can be provided to configure additional features (e.g., version provider).
// If telemetry is nil, a no-op telemetry implementation is used.
func New(cfg config.SDKConfig, pdp client.PDPClient, cache cache.DecisionCache, tel telemetry.Telemetry, opts ...Option) *SDK {
	// Default to no-op telemetry if not provided
	if tel == nil {
		tel = telemetry.NewNoop()
	}
	
	s := &SDK{
		cfg:   cfg,
		pdp:   pdp,
		cache: cache,
		tel:   tel,
	}
	
	// Apply options
	for _, opt := range opts {
		opt(s)
	}
	
	return s
}

// Decide evaluates a policy request and returns an enforcement decision.
// It handles tenant resolution, cache lookup, PDP calls, and fail mode behavior.
func (s *SDK) Decide(ctx context.Context, req policy.PolicyRequest) (decision.EnforcementResult, error) {
	return s.evaluate(ctx, req, false)
}

// Explain evaluates a policy request with explanation enabled and returns
// a detailed enforcement decision including trace information.
// It requires ExplainEnabled to be true in the SDK configuration.
func (s *SDK) Explain(ctx context.Context, req policy.PolicyRequest) (decision.EnforcementResult, error) {
	if !s.cfg.ExplainEnabled {
		reqID, _ := policy.RequestIDFromContext(ctx)
		return decision.EnforcementResult{}, BadRequest("EXPLAIN_DISABLED", "explain is disabled in SDK configuration", map[string]any{
			"request_id": reqID,
		})
	}
	return s.evaluate(ctx, req, true)
}

// evaluate is the shared implementation for Decide and Explain.
func (s *SDK) evaluate(ctx context.Context, req policy.PolicyRequest, explain bool) (decision.EnforcementResult, error) {
	// A) Normalize/validate inputs
	tenant, reqID, err := s.normalizeRequest(ctx, &req)
	if err != nil {
		return decision.EnforcementResult{}, err
	}
	
	// Validate required fields
	if req.Subject.ID == "" {
		return decision.EnforcementResult{}, BadRequest("INVALID_SUBJECT", "subject ID is required", map[string]any{
			"request_id": reqID,
		})
	}
	if req.Object.ID == "" {
		return decision.EnforcementResult{}, BadRequest("INVALID_OBJECT", "object ID is required", map[string]any{
			"request_id": reqID,
		})
	}
	if req.Action == "" {
		return decision.EnforcementResult{}, BadRequest("INVALID_ACTION", "action is required", map[string]any{
			"request_id": reqID,
		})
	}
	
	// B) Determine current policy versionId
	versionID := ""
	if s.versionProvider != nil {
		v, err := s.versionProvider.Current(ctx, tenant)
		if err != nil {
			s.tel.Warn("version provider failed", telemetry.Fields(
				"request_id", reqID,
				"tenant", tenant,
				"error", err.Error(),
			))
			s.tel.IncCounter(telemetry.MetricVersionRefreshTotal, telemetry.Labels(
				telemetry.LabelTenant, tenant,
				telemetry.LabelResult, "error",
			), 1)
			// Proceed without version in cache key (still possible to cache, just less safe)
			// Do not fail-open automatically; proceed and call PDP
		} else {
			versionID = v
			s.tel.IncCounter(telemetry.MetricVersionRefreshTotal, telemetry.Labels(
				telemetry.LabelTenant, tenant,
				telemetry.LabelResult, "ok",
			), 1)
		}
	}
	
	// C) Build cache key
	cacheKey := s.buildCacheKey(tenant, req, versionID, explain)
	
	// D) Cache Get (only for Decide, not Explain)
	if !explain && s.cache != nil {
		cached, found := s.cache.Get(cacheKey)
		if found {
			s.tel.IncCounter(telemetry.MetricCacheEventsTotal, telemetry.Labels(
				telemetry.LabelTenant, tenant,
				"type", "hit",
			), 1)
			s.tel.Debug("cache hit", telemetry.Fields(
				"request_id", reqID,
				"key", cacheKey,
			))
			
			// Return cached result with cache info
			cached.CacheInfo = &decision.CacheInfo{
				Hit: true,
				Key: cacheKey,
			}
			return cached, nil
		}
		
		// Cache miss
		s.tel.IncCounter(telemetry.MetricCacheEventsTotal, telemetry.Labels(
			telemetry.LabelTenant, tenant,
			"type", "miss",
		), 1)
		s.tel.Debug("cache miss", telemetry.Fields(
			"request_id", reqID,
			"key", cacheKey,
		))
	}
	
	// E) Call PDP
	// Note: The HTTP client will handle tenant resolution from context
	// We ensure tenant is in context for the client
	ctx = policy.WithTenant(ctx, tenant)
	ctx = policy.WithRequestID(ctx, reqID)
	
	// Set explain flag in request context for HTTP client
	// The HTTP client can extract this if needed
	if req.Context == nil {
		req.Context = make(map[string]interface{})
	}
	req.Context["explain"] = explain
	
	pdpStart := time.Now()
	pdpResp, err := s.pdp.Evaluate(ctx, req)
	pdpDuration := time.Since(pdpStart).Milliseconds()
	
	// Handle PDP response/error
	if err != nil {
		return s.handlePDPError(err, tenant, reqID, explain, pdpDuration)
	}
	
	// Convert PolicyResponse to EnforcementResult
	result := decision.EnforcementResult{
		Allowed:     pdpResp.Allowed,
		VersionID:   pdpResp.VersionID,
		Obligations: pdpResp.Obligations,
		Trace:       pdpResp.Trace,
		CacheInfo: &decision.CacheInfo{
			Hit: false,
			Key: cacheKey,
		},
	}
	
	// Set reason based on decision
	if result.Allowed {
		result.Reason = "ALLOW"
	} else {
		result.Reason = "DENY"
	}
	
	// Prefer version from response, fallback to provider version
	if result.VersionID == "" {
		result.VersionID = versionID
	}
	
	// Emit telemetry for successful PDP call
	decisionLabel := "deny"
	if result.Allowed {
		decisionLabel = "allow"
	}
	mode := "decide"
	if explain {
		mode = "explain"
	}
	
	s.tel.IncCounter(telemetry.MetricPDPRequestsTotal, telemetry.Labels(
		telemetry.LabelTenant, tenant,
		telemetry.LabelEndpoint, "evaluate",
		telemetry.LabelResult, "ok",
		telemetry.LabelStatus, "200",
		telemetry.LabelMode, mode,
	), 1)
	
	s.tel.ObserveHistogram(telemetry.MetricPDPRequestDurationMs, telemetry.Labels(
		telemetry.LabelTenant, tenant,
		telemetry.LabelEndpoint, "evaluate",
		telemetry.LabelMode, mode,
	), float64(pdpDuration))
	
	s.tel.Info("policy decision made", telemetry.Fields(
		"request_id", reqID,
		"tenant", tenant,
		"decision", decisionLabel,
		"duration_ms", pdpDuration,
		"version_id", result.VersionID,
	))
	
	// Cache the result (only for Decide, not Explain)
	if !explain && s.cache != nil {
		s.cache.Put(cacheKey, result)
		s.tel.IncCounter(telemetry.MetricCacheEventsTotal, telemetry.Labels(
			telemetry.LabelTenant, tenant,
			"type", "insert",
		), 1)
	}
	
	return result, nil
}

// normalizeRequest normalizes and validates the request, resolving tenant and request ID.
func (s *SDK) normalizeRequest(ctx context.Context, req *policy.PolicyRequest) (tenant, reqID string, err error) {
	// Resolve tenant: prefer req.Context["tenant"], then ctx, then cfg.DefaultTenant
	tenant = ""
	if req.Context != nil {
		if t, ok := req.Context["tenant"].(string); ok && t != "" {
			tenant = t
		}
	}
	if tenant == "" {
		if t, ok := policy.TenantFromContext(ctx); ok {
			tenant = t
		}
	}
	if tenant == "" {
		tenant = s.cfg.DefaultTenant
	}
	if tenant == "" {
		reqID, _ := policy.RequestIDFromContext(ctx)
		return "", reqID, BadRequest("MISSING_TENANT", "tenant is required", map[string]any{
			"request_id": reqID,
		})
	}
	
	// Resolve request ID: prefer from ctx, else generate
	reqID, ok := policy.RequestIDFromContext(ctx)
	if !ok || reqID == "" {
		reqID = NewUUID()
	}
	
	// Store request ID back in context
	ctx = policy.WithRequestID(ctx, reqID)
	
	return tenant, reqID, nil
}

// buildCacheKey constructs a stable cache key from the request components.
func (s *SDK) buildCacheKey(tenant string, req policy.PolicyRequest, versionID string, explain bool) string {
	parts := []string{
		tenant,
		req.Subject.Type,
		req.Subject.ID,
		req.Object.Type,
		req.Object.ID,
		req.Action,
	}
	
	// Add version ID if available
	if versionID != "" {
		parts = append(parts, versionID)
	} else {
		parts = append(parts, "noversion")
	}
	
	// Hash context if present
	if req.Context != nil && len(req.Context) > 0 {
		ctxHash, err := cache.HashJSON(req.Context)
		if err == nil {
			parts = append(parts, ctxHash)
		} else {
			parts = append(parts, "noctx")
		}
	} else {
		parts = append(parts, "noctx")
	}
	
	// Hash subject attributes if present
	if req.Subject.Attributes != nil && len(req.Subject.Attributes) > 0 {
		subjHash, err := cache.HashJSON(req.Subject.Attributes)
		if err == nil {
			parts = append(parts, subjHash)
		} else {
			parts = append(parts, "nosubjattrs")
		}
	} else {
		parts = append(parts, "nosubjattrs")
	}
	
	// Hash object attributes if present
	if req.Object.Attributes != nil && len(req.Object.Attributes) > 0 {
		objHash, err := cache.HashJSON(req.Object.Attributes)
		if err == nil {
			parts = append(parts, objHash)
		} else {
			parts = append(parts, "noobjattrs")
		}
	} else {
		parts = append(parts, "noobjattrs")
	}
	
	// Add explain suffix if this is an explain request
	if explain {
		parts = append(parts, "explain")
	}
	
	return cache.Key(parts...)
}

// handlePDPError handles PDP errors according to fail mode configuration.
func (s *SDK) handlePDPError(err error, tenant, reqID string, explain bool, durationMs int64) (decision.EnforcementResult, error) {
	mode := "decide"
	if explain {
		mode = "explain"
	}
	
	// Check if it's an ApiError
	apiErr, isAPIErr := err.(*client.ApiError)
	if !isAPIErr {
		// Try to normalize
		apiErr = client.NormalizeError(err, 0, reqID)
	}
	
	statusCode := apiErr.StatusCode
	resultLabel := "error"
	
	// Classify error
	is4xx := statusCode >= 400 && statusCode < 500
	isAuthz := statusCode == 401 || statusCode == 403
	
	// Emit telemetry
	statusStr := "0"
	if statusCode > 0 {
		statusStr = fmt.Sprintf("%d", statusCode)
	}
	s.tel.IncCounter(telemetry.MetricPDPRequestsTotal, telemetry.Labels(
		telemetry.LabelTenant, tenant,
		telemetry.LabelEndpoint, "evaluate",
		telemetry.LabelResult, resultLabel,
		telemetry.LabelStatus, statusStr,
		telemetry.LabelMode, mode,
	), 1)
	
	s.tel.ObserveHistogram(telemetry.MetricPDPRequestDurationMs, telemetry.Labels(
		telemetry.LabelTenant, tenant,
		telemetry.LabelEndpoint, "evaluate",
		telemetry.LabelMode, mode,
	), float64(durationMs))
	
	// Handle based on fail mode
	if s.cfg.FailMode == "fail_open" {
		// Fail open: allow access for transient/5xx/unavailable errors
		// For 4xx (bad request), still return error
		if is4xx && !isAuthz {
			// Bad request - return error
			s.tel.Error("PDP bad request", telemetry.Fields(
				"request_id", reqID,
				"tenant", tenant,
				"error", err.Error(),
				"status", statusCode,
			))
			return decision.EnforcementResult{}, err
		}
		
		// Transient/5xx/unavailable - fail open
		s.tel.Warn("PDP unavailable, failing open", telemetry.Fields(
			"request_id", reqID,
			"tenant", tenant,
			"error", err.Error(),
			"status", statusCode,
		))
		return decision.EnforcementResult{
			Allowed:   true,
			Reason:    "PDP_ERROR_FAIL_OPEN",
			VersionID: "",
		}, nil
	}
	
	// Fail closed (default): deny access
	// For 4xx bad request errors, return the error
	if is4xx && !isAuthz {
		s.tel.Error("PDP bad request", telemetry.Fields(
			"request_id", reqID,
			"tenant", tenant,
			"error", err.Error(),
			"status", statusCode,
		))
		return decision.EnforcementResult{}, err
	}
	
	// For authz errors (401/403) or 5xx/unavailable - deny (fail closed)
	s.tel.Warn("PDP error, failing closed", telemetry.Fields(
		"request_id", reqID,
		"tenant", tenant,
		"error", err.Error(),
		"status", statusCode,
	))
	return decision.EnforcementResult{
		Allowed:   false,
		Reason:    "PDP_ERROR_FAIL_CLOSED",
		VersionID: "",
	}, nil
}

