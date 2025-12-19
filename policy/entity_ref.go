package policy

// EntityRef represents a reference to an entity (subject or object) in a policy request.
// It is generic and not Kubernetes-specific, allowing the SDK to work with any entity type.
type EntityRef struct {
	// ID uniquely identifies the entity (e.g., UUID, string identifier)
	ID string `json:"id"`
	
	// Type categorizes the entity (e.g., "user", "service", "resource", "namespace")
	Type string `json:"type"`
	
	// Attributes are optional key-value pairs that provide additional context
	// about the entity (e.g., labels, metadata)
	Attributes map[string]string `json:"attributes,omitempty"`
}

