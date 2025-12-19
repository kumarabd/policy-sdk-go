package decision

import (
	"github.com/kumarabd/policy-sdk-go/policy"
)

// CacheInfo provides metadata about cache usage for a decision.
type CacheInfo struct {
	// Hit indicates whether the decision was retrieved from cache
	Hit bool `json:"hit"`
	
	// Key is the cache key used (if applicable)
	Key string `json:"key,omitempty"`
	
	// TTL is the time-to-live for the cached decision
	TTL string `json:"ttl,omitempty"`
}

// EnforcementResult represents the final enforcement decision returned by the SDK.
// It combines the policy response with additional metadata for the PEP.
type EnforcementResult struct {
	// Allowed indicates whether the requested action is permitted
	Allowed bool `json:"allowed"`
	
	// VersionID identifies the policy version used to make this decision
	VersionID string `json:"versionId"`
	
	// Reason provides a human-readable explanation of the decision
	Reason string `json:"reason,omitempty"`
	
	// Obligations are actions that must be fulfilled as part of the decision
	Obligations []policy.Obligation `json:"obligations,omitempty"`
	
	// Trace contains optional debugging/explanation information
	Trace map[string]interface{} `json:"trace,omitempty"`
	
	// CacheInfo provides metadata about cache usage
	CacheInfo *CacheInfo `json:"cacheInfo,omitempty"`
}

