package telemetry

// MetricSink defines the interface for emitting metrics (counters and histograms).
// This allows external metric systems (e.g., Prometheus, OpenTelemetry) to be
// integrated without adding dependencies to the SDK.
type MetricSink interface {
	// IncCounter increments a counter metric with the given name and labels.
	IncCounter(name string, labels map[string]string, v int64)

	// ObserveHistogram records a histogram observation with the given name, labels, and value.
	ObserveHistogram(name string, labels map[string]string, value float64)
}

// Logger defines the interface for structured logging.
// This is a subset of the Telemetry interface for log-only operations.
type Logger interface {
	Debug(msg string, fields map[string]any)
	Info(msg string, fields map[string]any)
	Warn(msg string, fields map[string]any)
	Error(msg string, fields map[string]any)
}

// noopLogger is a no-op logger implementation.
type noopLogger struct{}

func (n noopLogger) Debug(msg string, fields map[string]any) {}
func (n noopLogger) Info(msg string, fields map[string]any)  {}
func (n noopLogger) Warn(msg string, fields map[string]any)  {}
func (n noopLogger) Error(msg string, fields map[string]any) {}

// noopSink is a no-op metric sink implementation.
type noopSink struct{}

func (n noopSink) IncCounter(name string, labels map[string]string, v int64)             {}
func (n noopSink) ObserveHistogram(name string, labels map[string]string, value float64) {}

// CompositeTelemetry combines a Logger and MetricSink into a single Telemetry implementation.
// This allows separate handling of logs and metrics, enabling integration with
// different systems (e.g., structured logging + Prometheus metrics).
type CompositeTelemetry struct {
	logger Logger
	sink   MetricSink
}

// NewComposite creates a new composite telemetry that combines a logger and metric sink.
// If logger is nil, a no-op logger is used.
// If sink is nil, a no-op sink is used.
func NewComposite(logger Logger, sink MetricSink) Telemetry {
	if logger == nil {
		logger = noopLogger{}
	}
	if sink == nil {
		sink = noopSink{}
	}

	return &CompositeTelemetry{
		logger: logger,
		sink:   sink,
	}
}

// IncCounter delegates to the metric sink.
func (c *CompositeTelemetry) IncCounter(name string, labels map[string]string, v int64) {
	c.sink.IncCounter(name, labels, v)
}

// ObserveHistogram delegates to the metric sink.
func (c *CompositeTelemetry) ObserveHistogram(name string, labels map[string]string, value float64) {
	c.sink.ObserveHistogram(name, labels, value)
}

// Debug delegates to the logger.
func (c *CompositeTelemetry) Debug(msg string, fields map[string]any) {
	c.logger.Debug(msg, fields)
}

// Info delegates to the logger.
func (c *CompositeTelemetry) Info(msg string, fields map[string]any) {
	c.logger.Info(msg, fields)
}

// Warn delegates to the logger.
func (c *CompositeTelemetry) Warn(msg string, fields map[string]any) {
	c.logger.Warn(msg, fields)
}

// Error delegates to the logger.
func (c *CompositeTelemetry) Error(msg string, fields map[string]any) {
	c.logger.Error(msg, fields)
}
