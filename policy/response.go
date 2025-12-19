package policy

// PolicyResponse represents the response from the Policy Decision Point (PDP).
// It contains the decision, version information, and optional obligations and trace data.
type PolicyResponse struct {
	// Allowed indicates whether the requested action is permitted
	Allowed bool `json:"allowed"`
	
	// VersionID identifies the policy version used to make this decision
	// This is used for cache invalidation and traceability
	VersionID string `json:"versionId"`
	
	// Obligations are actions that must be fulfilled as part of the decision
	// (e.g., logging, transformation, notification)
	Obligations []Obligation `json:"obligations,omitempty"`
	
	// Trace contains optional debugging/explanation information about
	// how the decision was reached
	Trace map[string]interface{} `json:"trace,omitempty"`
}

