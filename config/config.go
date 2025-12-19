package config

import (
	"time"
)

// SDKConfig holds configuration for the PEP SDK runtime.
type SDKConfig struct {
	// DefaultTenant is the default tenant ID to use when not specified in requests
	DefaultTenant string `json:"defaultTenant" yaml:"defaultTenant"`
	
	// FailMode determines behavior when the PDP is unavailable:
	// "fail_closed" - deny access (default, more secure)
	// "fail_open" - allow access (less secure, but maintains availability)
	FailMode string `json:"failMode" yaml:"failMode"`
	
	// ExplainEnabled enables detailed explanation/trace information in responses
	ExplainEnabled bool `json:"explainEnabled" yaml:"explainEnabled"`
	
	// CacheMaxEntries is the maximum number of entries in the decision cache
	CacheMaxEntries int `json:"cacheMaxEntries" yaml:"cacheMaxEntries"`
	
	// CacheTTL is the time-to-live for cached decisions
	CacheTTL time.Duration `json:"cacheTTL" yaml:"cacheTTL"`
	
	// VersionRefreshInterval is how often to refresh the policy version
	// from the PDP (for cache invalidation)
	VersionRefreshInterval time.Duration `json:"versionRefreshInterval" yaml:"versionRefreshInterval"`
}

// Default returns a new SDKConfig with sensible default values.
func Default() SDKConfig {
	return SDKConfig{
		DefaultTenant:          "",
		FailMode:               "fail_closed",
		ExplainEnabled:         false,
		CacheMaxEntries:        10000,
		CacheTTL:               5 * time.Minute,
		// VersionRefreshInterval: Trade-off between freshness and load.
		// 2s provides good balance: versions stay fresh enough for cache invalidation
		// while not overwhelming the PDP with version checks.
		// For high-throughput scenarios, consider 5s; for low-latency requirements, 1s.
		VersionRefreshInterval: 2 * time.Second,
	}
}

