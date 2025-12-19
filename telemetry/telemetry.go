package telemetry

// Metric name constants for consistent naming across the SDK.
const (
	// MetricPDPRequestsTotal is the counter for total PDP requests
	MetricPDPRequestsTotal = "pep_sdk_pdp_requests_total"
	
	// MetricPDPRequestDurationMs is the histogram for PDP request duration in milliseconds
	MetricPDPRequestDurationMs = "pep_sdk_pdp_request_duration_ms"
	
	// MetricCacheEventsTotal is the counter for cache events (hits, misses, evictions)
	MetricCacheEventsTotal = "pep_sdk_cache_events_total"
	
	// MetricVersionRefreshTotal is the counter for version refresh operations
	MetricVersionRefreshTotal = "pep_sdk_version_refresh_total"
)

// Label key constants for consistent labeling across the SDK.
const (
	LabelTenant   = "tenant"
	LabelResult   = "result"
	LabelStatus   = "status"
	LabelEndpoint = "endpoint"
	LabelMode     = "mode"
)

// Telemetry defines the interface for emitting metrics and logs from the SDK.
// Implementations should be thread-safe and lightweight.
type Telemetry interface {
	// IncCounter increments a counter metric with the given name and labels.
	IncCounter(name string, labels map[string]string, v int64)
	
	// ObserveHistogram records a histogram observation with the given name, labels, and value.
	ObserveHistogram(name string, labels map[string]string, value float64)
	
	// Debug logs a debug-level message with optional fields.
	Debug(msg string, fields map[string]any)
	
	// Info logs an info-level message with optional fields.
	Info(msg string, fields map[string]any)
	
	// Warn logs a warning-level message with optional fields.
	Warn(msg string, fields map[string]any)
	
	// Error logs an error-level message with optional fields.
	Error(msg string, fields map[string]any)
}

