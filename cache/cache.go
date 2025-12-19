package cache

import (
	"github.com/kumarabd/policy-sdk-go/decision"
)

// DecisionCache defines the interface for caching policy decisions.
// This is a placeholder interface; implementations will be added in later steps.
type DecisionCache interface {
	// Get retrieves a cached decision by key.
	// Returns the decision and true if found, or false if not cached.
	Get(key string) (decision.EnforcementResult, bool)
	
	// Put stores a decision in the cache with the given key.
	Put(key string, res decision.EnforcementResult)
	
	// Delete removes a decision from the cache by key.
	Delete(key string)
	
	// Clear removes all entries from the cache.
	Clear()
}

