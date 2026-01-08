package cache

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
)

// keySeparator is used to join cache key parts.
// Using a character that's unlikely to appear in actual key values.
const keySeparator = "\x1f"

// Key builds a stable cache key from multiple parts.
// Parts are joined with a separator character to ensure uniqueness.
// This will be used in Step 5 when building decision cache keys.
//
// Example:
//
//	Key("tenant-123", "subject-456", "resource-789", "read")
//	returns: "tenant-123\x1fsubject-456\x1fresource-789\x1fread"
func Key(parts ...string) string {
	return strings.Join(parts, keySeparator)
}

// HashJSON computes a SHA256 hash of the JSON representation of a value.
// This is useful for creating stable cache keys from large or complex objects
// (e.g., policy context, attributes).
//
// Returns the hex-encoded hash string, or an error if JSON marshaling fails.
//
// Example:
//
//	hash, err := HashJSON(map[string]interface{}{"key": "value"})
//	// hash = "a665a45920422f9d417e4867efdc4fb8a04a1f3fff1fa07e998e86f7f7a27ae3"
func HashJSON(v any) (string, error) {
	jsonBytes, err := json.Marshal(v)
	if err != nil {
		return "", fmt.Errorf("failed to marshal to JSON: %w", err)
	}

	hash := sha256.Sum256(jsonBytes)
	return hex.EncodeToString(hash[:]), nil
}
