package telemetry

import (
	"encoding/json"
	"fmt"
	"io"
	"sync"
	"time"
)

// JSONLogger is a structured JSON logger that writes log entries as JSON lines.
// It is thread-safe and can be used concurrently.
type JSONLogger struct {
	mu    sync.Mutex
	out   io.Writer
	level string // "debug"|"info"|"warn"|"error"
}

// NewJSONLogger creates a new JSON logger that writes to the given output.
// Level must be one of: "debug", "info", "warn", "error".
// Logs at or above the specified level will be emitted.
func NewJSONLogger(out io.Writer, level string) *JSONLogger {
	return &JSONLogger{
		out:   out,
		level: level,
	}
}

// logEntry represents a single log entry.
type logEntry struct {
	TS     string         `json:"ts"`
	Level  string         `json:"level"`
	Msg    string         `json:"msg"`
	Fields map[string]any `json:"fields,omitempty"`
}

// shouldLog returns true if the given level should be logged.
func (j *JSONLogger) shouldLog(level string) bool {
	levels := map[string]int{
		"debug": 0,
		"info":  1,
		"warn":  2,
		"error": 3,
	}
	
	currentLevel, ok := levels[j.level]
	if !ok {
		currentLevel = 1 // default to info
	}
	
	logLevel, ok := levels[level]
	if !ok {
		return false
	}
	
	return logLevel >= currentLevel
}

// log writes a log entry at the given level.
func (j *JSONLogger) log(level, msg string, fields map[string]any) {
	if !j.shouldLog(level) {
		return
	}
	
	entry := logEntry{
		TS:     time.Now().Format(time.RFC3339Nano),
		Level:  level,
		Msg:    msg,
		Fields: fields,
	}
	
	j.mu.Lock()
	defer j.mu.Unlock()
	
	jsonBytes, err := json.Marshal(entry)
	if err != nil {
		// Fallback to simple format if JSON marshaling fails
		fmt.Fprintf(j.out, `{"ts":"%s","level":"%s","msg":"%s","error":"failed to marshal fields"}`+"\n",
			time.Now().Format(time.RFC3339Nano), level, msg)
		return
	}
	
	j.out.Write(jsonBytes)
	j.out.Write([]byte("\n"))
}

// Debug logs a debug-level message.
func (j *JSONLogger) Debug(msg string, fields map[string]any) {
	j.log("debug", msg, fields)
}

// Info logs an info-level message.
func (j *JSONLogger) Info(msg string, fields map[string]any) {
	j.log("info", msg, fields)
}

// Warn logs a warning-level message.
func (j *JSONLogger) Warn(msg string, fields map[string]any) {
	j.log("warn", msg, fields)
}

// Error logs an error-level message.
func (j *JSONLogger) Error(msg string, fields map[string]any) {
	j.log("error", msg, fields)
}

// IncCounter is a no-op for JSONLogger to avoid log noise.
// Metrics should be handled by a MetricSink in a CompositeTelemetry.
func (j *JSONLogger) IncCounter(name string, labels map[string]string, v int64) {
	// No-op: metrics are not logged by default
}

// ObserveHistogram is a no-op for JSONLogger to avoid log noise.
// Metrics should be handled by a MetricSink in a CompositeTelemetry.
func (j *JSONLogger) ObserveHistogram(name string, labels map[string]string, value float64) {
	// No-op: metrics are not logged by default
}

