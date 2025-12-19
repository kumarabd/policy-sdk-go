package policy

// Obligation represents an action or requirement that must be fulfilled
// as part of the policy decision. Obligations are returned by the PDP
// and must be enforced by the PEP.
type Obligation struct {
	// ID uniquely identifies the obligation
	ID string `json:"id"`
	
	// Type categorizes the obligation (e.g., "log", "transform", "notify")
	Type string `json:"type"`
	
	// Parameters are key-value pairs that specify how the obligation
	// should be fulfilled
	Parameters map[string]interface{} `json:"parameters,omitempty"`
}

