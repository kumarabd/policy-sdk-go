package version

import (
	"context"
	"errors"
)

var (
	// ErrNoTenant is returned when a tenant is required but not provided
	ErrNoTenant = errors.New("tenant is required")
	
	// ErrUnavailable is returned when the version provider cannot retrieve the current version
	ErrUnavailable = errors.New("version provider unavailable")
)

// VersionProvider defines the interface for retrieving the current policy version
// for a given tenant. Implementations must be safe for concurrent use.
type VersionProvider interface {
	// Current returns the current policy version identifier for the tenant.
	// The version identifier is a string that uniquely identifies the policy
	// version (e.g., "rev:12345" for numeric revisions).
	// Must be safe for concurrent use.
	Current(ctx context.Context, tenant string) (string, error)
}

// Refreshable is an optional interface that version providers can implement
// to support explicit refresh operations. This will be used later for
// proactive cache invalidation.
type Refreshable interface {
	// Refresh forces a refresh of the current version for the tenant,
	// bypassing any caching mechanisms.
	Refresh(ctx context.Context, tenant string) (string, error)
}

