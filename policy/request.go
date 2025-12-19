package policy

// PolicyRequest represents a request to evaluate a policy decision.
// It is generic and not tied to any specific platform (e.g., Kubernetes).
type PolicyRequest struct {
	// Subject is the entity requesting access (e.g., user, service account)
	Subject EntityRef `json:"subject"`
	
	// Object is the entity being accessed (e.g., resource, API endpoint)
	Object EntityRef `json:"object"`
	
	// Action is the operation being requested (e.g., "read", "write", "delete")
	Action string `json:"action"`
	
	// Context provides additional information that may be relevant to the decision
	// (e.g., request metadata, environment variables)
	Context map[string]interface{} `json:"context,omitempty"`
}

