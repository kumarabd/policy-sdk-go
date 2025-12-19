package telemetry

// NoopTelemetry is a no-op implementation of the Telemetry interface.
// All methods are empty and do nothing. This is useful as a default
// when telemetry is not needed or for testing.
type NoopTelemetry struct{}

// IncCounter is a no-op.
func (n NoopTelemetry) IncCounter(name string, labels map[string]string, v int64) {}

// ObserveHistogram is a no-op.
func (n NoopTelemetry) ObserveHistogram(name string, labels map[string]string, value float64) {}

// Debug is a no-op.
func (n NoopTelemetry) Debug(msg string, fields map[string]any) {}

// Info is a no-op.
func (n NoopTelemetry) Info(msg string, fields map[string]any) {}

// Warn is a no-op.
func (n NoopTelemetry) Warn(msg string, fields map[string]any) {}

// Error is a no-op.
func (n NoopTelemetry) Error(msg string, fields map[string]any) {}

// Default is a default no-op telemetry instance.
var Default = NoopTelemetry{}

// NewNoop returns a new no-op telemetry instance.
func NewNoop() Telemetry {
	return NoopTelemetry{}
}

