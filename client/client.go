package client

import (
	"context"
	
	"github.com/kumarabd/policy-sdk-go/policy"
)

// PDPClient defines the interface for communicating with a Policy Decision Point (PDP).
// This is a placeholder interface; implementations will be added in later steps.
type PDPClient interface {
	// Evaluate sends a policy request to the PDP and returns the policy response.
	// The context can be used for cancellation and timeout control.
	Evaluate(ctx context.Context, req policy.PolicyRequest) (policy.PolicyResponse, error)
}

