package telemetry

// Labels creates a map[string]string from key-value pairs.
// Pairs must be even in number (key, value, key, value, ...).
// If pairs is odd, the last key will have an empty value.
//
// Example:
//   Labels("tenant", "t1", "status", "ok")
//   returns: map[string]string{"tenant": "t1", "status": "ok"}
func Labels(kv ...string) map[string]string {
	result := make(map[string]string, len(kv)/2)
	for i := 0; i < len(kv)-1; i += 2 {
		result[kv[i]] = kv[i+1]
	}
	return result
}

// Fields creates a map[string]any from key-value pairs.
// Pairs must be even in number (key, value, key, value, ...).
// If pairs is odd, the last key will have nil value.
//
// Example:
//   Fields("request_id", "req-123", "duration_ms", 42.5)
//   returns: map[string]any{"request_id": "req-123", "duration_ms": 42.5}
func Fields(kv ...any) map[string]any {
	result := make(map[string]any, len(kv)/2)
	for i := 0; i < len(kv)-1; i += 2 {
		key, ok := kv[i].(string)
		if !ok {
			continue
		}
		result[key] = kv[i+1]
	}
	return result
}

// MergeLabels merges two label maps, with b taking precedence over a.
// Returns a new map. Handles nil maps safely.
//
// Example:
//   MergeLabels(map[string]string{"a": "1"}, map[string]string{"b": "2"})
//   returns: map[string]string{"a": "1", "b": "2"}
func MergeLabels(a, b map[string]string) map[string]string {
	result := make(map[string]string)
	
	// Copy a
	if a != nil {
		for k, v := range a {
			result[k] = v
		}
	}
	
	// Override with b
	if b != nil {
		for k, v := range b {
			result[k] = v
		}
	}
	
	return result
}

// MergeFields merges two field maps, with b taking precedence over a.
// Returns a new map. Handles nil maps safely.
//
// Example:
//   MergeFields(map[string]any{"a": 1}, map[string]any{"b": 2})
//   returns: map[string]any{"a": 1, "b": 2}
func MergeFields(a, b map[string]any) map[string]any {
	result := make(map[string]any)
	
	// Copy a
	if a != nil {
		for k, v := range a {
			result[k] = v
		}
	}
	
	// Override with b
	if b != nil {
		for k, v := range b {
			result[k] = v
		}
	}
	
	return result
}

