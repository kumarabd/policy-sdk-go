package policy

import (
	"context"
	"errors"
)

type contextKey string

const (
	requestIDKey contextKey = "request_id"
	tenantKey    contextKey = "tenant"
)

var (
	// ErrNoTenant is returned when a tenant cannot be resolved
	ErrNoTenant = errors.New("tenant is required")
)

// WithRequestID adds a request ID to the context.
// This is used for request tracing and correlation.
func WithRequestID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, requestIDKey, id)
}

// RequestIDFromContext extracts the request ID from the context.
// Returns the request ID and true if present, or empty string and false if not.
func RequestIDFromContext(ctx context.Context) (string, bool) {
	id, ok := ctx.Value(requestIDKey).(string)
	return id, ok
}

// WithTenant adds a tenant ID to the context.
// This allows tenant information to be propagated through the call chain.
func WithTenant(ctx context.Context, tenant string) context.Context {
	return context.WithValue(ctx, tenantKey, tenant)
}

// TenantFromContext extracts the tenant ID from the context.
// Returns the tenant ID and true if present, or empty string and false if not.
func TenantFromContext(ctx context.Context) (string, bool) {
	tenant, ok := ctx.Value(tenantKey).(string)
	return tenant, ok
}

// ResolveTenant resolves the tenant ID from multiple sources in priority order:
// 1. Explicit request tenant (if provided)
// 2. Context tenant (if set via WithTenant)
// 3. Default tenant (from config)
//
// Returns an error if no tenant can be resolved.
func ResolveTenant(reqTenant string, ctx context.Context, defaultTenant string) (string, error) {
	// Priority 1: Explicit request tenant
	if reqTenant != "" {
		return reqTenant, nil
	}
	
	// Priority 2: Context tenant
	if tenant, ok := TenantFromContext(ctx); ok && tenant != "" {
		return tenant, nil
	}
	
	// Priority 3: Default tenant
	if defaultTenant != "" {
		return defaultTenant, nil
	}
	
	return "", ErrNoTenant
}

