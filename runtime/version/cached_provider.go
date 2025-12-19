package version

import (
	"context"
	"sync"
	"time"
)

// cachedEntry holds a cached version value with metadata.
type cachedEntry struct {
	version   string
	fetchedAt time.Time
	lastErr   error
}

// CachedProvider wraps a VersionProvider with in-memory caching.
// It caches version values per tenant with a TTL-based refresh interval.
//
// Behavior on upstream failure:
// - If a cached version exists and is not expired, it returns the cached version
//   with nil error (degraded mode). The last error is stored for inspection.
// - If no cached version exists or it's expired, it returns the upstream error.
//
// This design prioritizes availability: for authorization PEPs, using a slightly
// stale version is preferable to failing open or closed during transient PDP outages.
// The LastError() method allows callers to detect degraded mode.
type CachedProvider struct {
	upstream VersionProvider
	ttl      time.Duration
	mu       sync.RWMutex
	byTenant map[string]cachedEntry
	clock    func() time.Time
}

// NewCachedProvider creates a new cached version provider.
// If ttl is zero, it defaults to 2 seconds.
func NewCachedProvider(upstream VersionProvider, ttl time.Duration) *CachedProvider {
	if ttl == 0 {
		ttl = 2 * time.Second
	}
	
	return &CachedProvider{
		upstream: upstream,
		ttl:      ttl,
		byTenant: make(map[string]cachedEntry),
		clock:    time.Now,
	}
}

// Current returns the current policy version for the tenant.
// It uses cached values when available and not expired, otherwise fetches from upstream.
func (c *CachedProvider) Current(ctx context.Context, tenant string) (string, error) {
	if tenant == "" {
		return "", ErrNoTenant
	}
	
	now := c.clock()
	
	// Check cache
	c.mu.RLock()
	entry, exists := c.byTenant[tenant]
	cached := exists && now.Sub(entry.fetchedAt) < c.ttl
	c.mu.RUnlock()
	
	// Return cached value if still valid
	if cached {
		// Return cached version even if there was a previous error
		// This is degraded mode - we prefer availability over freshness
		return entry.version, nil
	}
	
	// Cache expired or doesn't exist - fetch from upstream
	version, err := c.upstream.Current(ctx, tenant)
	
	c.mu.Lock()
	defer c.mu.Unlock()
	
	if err != nil {
		// On failure, check if we have a stale cached version
		if exists {
			// Return stale cached version with nil error (degraded mode)
			// Store the error for inspection via LastError()
			c.byTenant[tenant] = cachedEntry{
				version:   entry.version,
				fetchedAt: entry.fetchedAt,
				lastErr:   err,
			}
			// TODO: Signal degraded mode via telemetry
			return entry.version, nil
		}
		// No cached version - return error
		return "", err
	}
	
	// Success - update cache
	c.byTenant[tenant] = cachedEntry{
		version:   version,
		fetchedAt: now,
		lastErr:   nil,
	}
	
	return version, nil
}

// LastError returns the last error encountered when fetching the version for the tenant.
// This allows callers to detect degraded mode (using cached version due to upstream failure).
func (c *CachedProvider) LastError(tenant string) error {
	c.mu.RLock()
	defer c.mu.RUnlock()
	
	entry, exists := c.byTenant[tenant]
	if !exists {
		return nil
	}
	
	return entry.lastErr
}

// Refresh implements the Refreshable interface if the upstream provider supports it.
func (c *CachedProvider) Refresh(ctx context.Context, tenant string) (string, error) {
	if refreshable, ok := c.upstream.(Refreshable); ok {
		version, err := refreshable.Refresh(ctx, tenant)
		if err != nil {
			return "", err
		}
		
		// Update cache with fresh value
		c.mu.Lock()
		c.byTenant[tenant] = cachedEntry{
			version:   version,
			fetchedAt: c.clock(),
			lastErr:   nil,
		}
		c.mu.Unlock()
		
		return version, nil
	}
	
	// Upstream doesn't support refresh - just fetch normally
	return c.Current(ctx, tenant)
}

