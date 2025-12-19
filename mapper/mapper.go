package mapper

import (
	"context"
	
	"github.com/kumarabd/policy-sdk-go/policy"
)

// Mapper defines a generic interface for mapping domain-specific types
// to policy requests. This allows the SDK to work with any input type.
type Mapper[T any] interface {
	// Map converts a domain-specific input type to a policy request.
	// The context can be used for cancellation and passing request-scoped data.
	Map(ctx context.Context, in T) (policy.PolicyRequest, error)
}

