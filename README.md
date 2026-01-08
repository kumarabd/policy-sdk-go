# Policy SDK Go

A generic, production-ready SDK for building Policy Enforcement Points (PEPs) that interact with Policy Decision Points (PDPs).

## Overview

The Policy SDK Go provides a shared core library for building PEPs that consult a PDP for authorization decisions. This SDK is designed to be:

- **Generic**: Not tied to any specific platform (Kubernetes, AWS, etc.)
- **Composable**: Modular components that can be combined as needed
- **Observable**: Built-in telemetry hooks for monitoring and debugging
- **Production-Ready**: Includes caching, error handling, and fail modes

## Quick Start

```go
import (
    "context"
    "github.com/kumarabd/policy-sdk-go/cache"
    "github.com/kumarabd/policy-sdk-go/client"
    "github.com/kumarabd/policy-sdk-go/config"
    "github.com/kumarabd/policy-sdk-go/policy"
    "github.com/kumarabd/policy-sdk-go/runtime"
    "github.com/kumarabd/policy-sdk-go/runtime/version"
    "github.com/kumarabd/policy-sdk-go/telemetry"
)

// 1. Create configuration
cfg := config.Default()
cfg.DefaultTenant = "tenant-123"
cfg.FailMode = "fail_closed"

// 2. Build HTTP PDP client
pdpClient := client.NewHTTPClient(client.HTTPClientConfig{
    BaseURL:      "http://localhost:8500",
    EvaluatePath: "/api/v1/evaluate",
    Timeout:      10 * time.Second,
})

// 3. Build version provider (optional, for cache invalidation)
httpProvider := version.NewHTTPProvider(version.HTTPProviderConfig{
    BaseURL: "http://localhost:8500",
    Path:    "/api/v1/revisions/current",
})
cachedProvider := version.NewCachedProvider(httpProvider, 2*time.Second)

// 4. Build decision cache
decisionCache := cache.NewLRUCache(50000, 30*time.Second)

// 5. Build telemetry (optional)
logger := telemetry.NewJSONLogger(os.Stdout, "info")

// 6. Create SDK
sdk := runtime.New(
    cfg,
    pdpClient,
    decisionCache,
    logger,
    runtime.WithVersionProvider(cachedProvider),
)

// 7. Make a decision
req := policy.PolicyRequest{
    Subject: policy.EntityRef{ID: "subject-123", Type: "subject"},
    Object:  policy.EntityRef{ID: "resource-456", Type: "resource"},
    Action:  "read",
}

ctx := policy.WithTenant(context.Background(), "tenant-123")
result, err := sdk.Decide(ctx, req)
if err != nil {
    // Handle error
}

if result.Allowed {
    // Allow access
} else {
    // Deny access
}
```

See `examples/basic/main.go` for a complete working example.

## Role and Boundaries

### What This SDK Does

- **Provides a unified interface** for calling a PDP and returning enforcement decisions
- **Manages decision caching** to improve performance and reduce PDP load
- **Provides telemetry hooks** for monitoring and debugging
- **Handles error scenarios** with configurable fail modes (fail-closed vs fail-open)
- **Supports explanation/trace** for debugging policy decisions

### What This SDK Does NOT Do

- **Does NOT intercept traffic** - it's a library, not a proxy or interceptor
- **Is NOT Kubernetes-specific** - it's generic and can be used with any platform
- **Is NOT a Policy Information Point (PIP)** - it only calls the PDP, it doesn't collect policy information
- **Does NOT implement webhook logic** - that will be in a separate Kubernetes webhook PEP that uses this SDK

## Architecture

```
┌─────────────────────────────────────────────────────────┐
│                    PEP Implementation                    │
│              (e.g., Kubernetes Webhook)                  │
└──────────────────────┬──────────────────────────────────┘
                       │
                       │ uses
                       ▼
┌─────────────────────────────────────────────────────────┐
│                      PEP SDK                            │
│  ┌──────────┐  ┌──────────┐  ┌──────────┐  ┌─────────┐│
│  │ Runtime  │  │  Client  │  │  Cache   │  │Telemetry││
│  └──────────┘  └──────────┘  └──────────┘  └─────────┘│
└──────────────────────┬──────────────────────────────────┘
                       │
                       │ calls
                       ▼
┌─────────────────────────────────────────────────────────┐
│                    Policy Decision Point (PDP)          │
│              (policy-machine server)                     │
└─────────────────────────────────────────────────────────┘
```

## Package Structure

- **`config/`** - SDK configuration and defaults
- **`policy/`** - Policy request/response types (EntityRef, PolicyRequest, PolicyResponse, Obligation)
- **`decision/`** - Decision types (EnforcementResult, CacheInfo)
- **`client/`** - PDP client interface (placeholder, implementation in later steps)
- **`cache/`** - Decision cache interface (placeholder, implementation in later steps)
- **`telemetry/`** - Telemetry interface (placeholder, implementation in later steps)
- **`mapper/`** - Generic mapper interface for converting domain types to policy requests
- **`runtime/`** - SDK orchestrator that coordinates all components
  - **`runtime/version/`** - Version provider subsystem for policy version tracking

## Usage Example (Future)

```go
// Create SDK with configuration
cfg := config.Default()
cfg.DefaultTenant = "tenant-123"
cfg.FailMode = "fail_closed"

// Initialize HTTP client for PDP
pdpClient := client.NewHTTPClient(client.HTTPClientConfig{
    BaseURL:      "http://localhost:8500",
    EvaluatePath: "/api/v1/evaluate",  // or "/v1/evaluate" for UI canonical
    Timeout:      10 * time.Second,
    StaticHeaders: map[string]string{
        "Authorization": "Bearer <token>",
    },
})

// Initialize dependencies (will be implemented in later steps)
decisionCache := cache.New(...)
telemetry := telemetry.New(...)

// Create SDK instance
sdk := runtime.New(cfg, pdpClient, decisionCache, telemetry)

// Make a policy decision
req := policy.PolicyRequest{
    Subject: policy.EntityRef{ID: "subject-123", Type: "subject"},
    Object:  policy.EntityRef{ID: "resource-456", Type: "resource"},
    Action:  "read",
}

// Add tenant to context
ctx := policy.WithTenant(context.Background(), "tenant-123")

result, err := sdk.Decide(ctx, req)
if err != nil {
    // Handle error (check with client.IsUnauthorized, client.IsUnavailable, etc.)
    if client.IsUnavailable(err) {
        // Service unavailable - handle gracefully
    }
    return
}

if result.Allowed {
    // Allow access
} else {
    // Deny access
}
```

## HTTP Client Configuration

The SDK provides an HTTP client implementation (`client.HTTPClient`) that can be configured to call your policy service:

### Endpoint Configuration

The `EvaluatePath` can be configured to match your server's API:

- **`/api/v1/evaluate`** - Current policy-machine server endpoint
- **`/v1/evaluate`** - UI canonical endpoint (default)
- **`/api/v1/authorize`** - Alternative authorization endpoint

Example:
```go
pdpClient := client.NewHTTPClient(client.HTTPClientConfig{
    BaseURL:      "http://localhost:8500",
    EvaluatePath: "/api/v1/evaluate",  // Use your server's endpoint
    Timeout:      10 * time.Second,
})
```

### Error Handling

The HTTP client normalizes all errors into `client.ApiError` with:
- `StatusCode` - HTTP status code (0 for network errors)
- `Code` - Machine-readable error code (e.g., "MISSING_TENANT", "UNAVAILABLE")
- `Message` - Human-readable error message
- `RequestID` - Request ID for correlation
- `Details` - Additional error context

Use helper functions to check error types:
```go
if client.IsUnauthorized(err) {
    // Handle 401
} else if client.IsUnavailable(err) {
    // Handle network/5xx errors
} else if client.IsRateLimited(err) {
    // Handle 429
}
```

### Tenant Resolution

The client resolves tenant in this priority order:
1. From request context (if set via `policy.WithTenant()`)
2. From `PolicyRequest.Context["tenant"]` (if present)
3. Returns error if tenant cannot be resolved

Note: We will standardize endpoint paths in a future step. For now, keep it configurable.

## Version Provider

The SDK includes a version provider subsystem (`runtime/version/`) that tracks policy versions for cache invalidation. This is critical for ensuring cached decisions remain valid when policies change.

### Components

- **`VersionProvider` interface**: Defines how to retrieve the current policy version for a tenant
- **`HTTPProvider`**: Implementation that calls the PDP's `/api/v1/revisions/current` or `/api/v1/meta` endpoint
- **`CachedProvider`**: Wraps any VersionProvider with in-memory caching and TTL-based refresh

### Usage

```go
// Create HTTP version provider
httpProvider := version.NewHTTPProvider(version.HTTPProviderConfig{
    BaseURL: "http://localhost:8500",
    Path: "/api/v1/revisions/current",
    Timeout: 5 * time.Second,
})

// Wrap with caching (2s TTL)
cachedProvider := version.NewCachedProvider(httpProvider, 2 * time.Second)

// Use in SDK
sdk := runtime.New(cfg, pdpClient, decisionCache, telemetry,
    runtime.WithVersionProvider(cachedProvider),
)
```

### Cache Invalidation Strategy

Decisions will be keyed by policy version (e.g., `"rev:12345"`). When a new policy version is detected:
1. The version provider returns the new version
2. The runtime invalidates all cached decisions for the old version
3. New decisions are cached with the new version key

This ensures that policy changes are reflected immediately without requiring manual cache clearing.

### Degraded Mode

The `CachedProvider` implements a degraded mode for availability:
- If the upstream PDP is unavailable, it returns the last known cached version
- This prevents authorization failures during transient PDP outages
- The `LastError()` method allows detection of degraded mode

## DecisionCache

The SDK provides a production-ready in-memory decision cache (`cache.LRUCache`) that implements the `DecisionCache` interface.

### Features

- **Bounded Size**: Configurable maximum number of entries (default: 10,000)
- **Optional TTL**: Time-to-live per entry (0 = disabled, default: 30s)
- **LRU Eviction**: Least recently used entries are evicted when capacity is reached
- **Thread-Safe**: All operations are protected by mutex
- **Lazy Expiration**: Expired entries are removed on access (no background goroutine)
- **Observability**: Optional event callbacks for metrics (hits, misses, evictions, etc.)

### Usage

```go
// Create cache with default settings (10k entries, 30s TTL)
cache := cache.NewLRUCache(0, 30*time.Second)

// Create cache with custom settings and event callback
cache := cache.NewLRUCache(
    50000,              // 50k entries
    5*time.Second,      // 5s TTL
    cache.WithOnEvent(func(event cache.CacheEvent) {
        // Emit metrics
        metrics.IncCounter("cache_"+string(event.Type), map[string]string{}, 1)
    }),
)

// Use cache
cache.Put("key1", decision)
result, found := cache.Get("key1")
if found {
    // Use cached decision
}
```

### Recommended Settings

For Kubernetes webhook PEPs:
- **Max Entries**: 50,000 (handles high-throughput scenarios)
- **TTL**: 5-30 seconds depending on policy churn
  - Low churn (policies change rarely): 30s
  - High churn (frequent policy updates): 5s
- **Event Callbacks**: Attach metrics hooks to track cache performance

### Cache Keys

The cache provides utilities for building stable cache keys:

```go
// Simple key from parts
key := cache.Key("tenant-123", "subject-456", "resource-789", "read")

// Hash large/complex objects
hash, err := cache.HashJSON(map[string]interface{}{
    "attributes": largeMap,
    "context": complexObject,
})
key := cache.Key("tenant-123", hash)
```

These utilities will be used in Step 5 when building decision cache keys that include policy version, subject, object, and action.

## Telemetry

The SDK provides a flexible telemetry system for metrics and structured logging. Telemetry is optional and defaults to a no-op implementation.

### Interface

The `Telemetry` interface provides:
- **Metrics**: `IncCounter()` and `ObserveHistogram()` for counters and histograms
- **Logging**: `Debug()`, `Info()`, `Warn()`, and `Error()` for structured logging

### Default Behavior

If no telemetry is provided to `runtime.New()`, a no-op implementation is used automatically:

```go
sdk := runtime.New(cfg, pdpClient, cache, nil) // nil -> no-op telemetry
```

### JSON Logger

For structured logging, use the JSON logger:

```go
import (
    "os"
    "github.com/kumarabd/policy-sdk-go/telemetry"
)

logger := telemetry.NewJSONLogger(os.Stdout, "info")
sdk := runtime.New(cfg, pdpClient, cache, logger)
```

The JSON logger produces log lines in this format:
```json
{
  "ts": "2024-01-01T12:00:00.000000000Z",
  "level": "info",
  "msg": "Policy decision made",
  "fields": {
    "request_id": "req-123",
    "tenant": "tenant-456",
    "allowed": true
  }
}
```

### Composite Telemetry

For separate handling of logs and metrics, use composite telemetry:

```go
// Create logger
logger := telemetry.NewJSONLogger(os.Stdout, "info")

// Create metric sink (implement MetricSink interface)
sink := &MyPrometheusSink{} // Your implementation

// Combine them
telemetry := telemetry.NewComposite(logger, sink)
sdk := runtime.New(cfg, pdpClient, cache, telemetry)
```

This allows you to:
- Send logs to structured logging systems (e.g., JSON files, log aggregators)
- Send metrics to metric systems (e.g., Prometheus, OpenTelemetry)
- Implement `MetricSink` outside the SDK without adding dependencies

### Metric Names

The SDK uses these metric names (defined as constants in `telemetry` package):

- `pep_sdk_pdp_requests_total` - Counter for total PDP requests
- `pep_sdk_pdp_request_duration_ms` - Histogram for PDP request duration (milliseconds)
- `pep_sdk_cache_events_total` - Counter for cache events (hits, misses, evictions)
- `pep_sdk_version_refresh_total` - Counter for version refresh operations

### Label Keys

Common label keys (defined as constants):

- `tenant` - Tenant ID
- `result` - Result of operation (e.g., "allowed", "denied")
- `status` - Status code or status (e.g., "success", "error")
- `endpoint` - API endpoint name
- `mode` - Operation mode (e.g., "cache", "direct")

### Convenience Helpers

The telemetry package provides helpers for building labels and fields:

```go
// Build labels
labels := telemetry.Labels(
    telemetry.LabelTenant, "tenant-123",
    telemetry.LabelResult, "allowed",
)

// Build fields
fields := telemetry.Fields(
    "request_id", "req-123",
    "duration_ms", 42.5,
)

// Merge labels/fields
merged := telemetry.MergeLabels(baseLabels, additionalLabels)
```

### Example: Custom Metric Sink

```go
type PrometheusSink struct {
    // Your Prometheus client
}

func (p *PrometheusSink) IncCounter(name string, labels map[string]string, v int64) {
    // Emit to Prometheus
}

func (p *PrometheusSink) ObserveHistogram(name string, labels map[string]string, value float64) {
    // Emit to Prometheus
}

// Use it
sink := &PrometheusSink{}
logger := telemetry.NewJSONLogger(os.Stdout, "info")
telemetry := telemetry.NewComposite(logger, sink)
sdk := runtime.New(cfg, pdpClient, cache, telemetry)
```

## Implementation Status

**Step 0**: Package skeleton, types, and interfaces defined. Stub implementations that return "not implemented".

**Step 1**: Version provider subsystem implemented:
- VersionProvider interface and HTTP implementation
- Cached provider with TTL-based refresh
- Request ID and tenant context helpers
- SDK updated to accept optional version provider

**Step 2**: HTTP PDP client implemented:
- HTTPClient with configurable endpoints and timeouts
- Error normalization into ApiError with status codes and error codes
- Support for both `/api/v1/evaluate` and `/v1/evaluate` endpoints
- Optional GetCurrentRevision method for version provider reuse
- Request ID and tenant propagation

**Step 3**: Decision cache implemented:
- LRUCache with bounded size and optional TTL support
- Thread-safe with mutex protection
- Event callbacks for observability (hits, misses, evictions, etc.)
- Cache key utilities for building stable keys
- Lazy expiration (expired entries removed on access)

**Step 4 (Current)**: Telemetry and structured logging implemented:
- Telemetry interface with metrics and logging methods
- No-op default implementation
- JSON logger for structured logging
- Composite telemetry combining logger and metric sink
- Convenience helpers for labels and fields
- SDK defaults to no-op telemetry if not provided

**Next Steps**:
- Step 5: Implement runtime orchestration logic (Decide/Explain with caching)
- Step 6: Build Kubernetes webhook PEP using this SDK

## Runtime Flow

The SDK runtime (`runtime.SDK`) orchestrates the complete policy evaluation flow:

1. **Request Normalization**: Resolves tenant and request ID, validates required fields
2. **Version Resolution**: Fetches current policy version (if version provider configured)
3. **Cache Lookup**: Builds cache key and checks for cached decision
4. **PDP Evaluation**: Calls PDP if cache miss or Explain request
5. **Error Handling**: Applies fail mode (fail_closed/fail_open) based on configuration
6. **Cache Storage**: Stores decision in cache (for Decide only)
7. **Telemetry**: Emits metrics and logs throughout the flow

### Cache Key Structure

Cache keys include:
- Tenant ID
- Subject type and ID
- Object type and ID
- Action
- Policy version ID (if available)
- Hashed context (if present)
- Hashed subject attributes (if present)
- Hashed object attributes (if present)
- "explain" suffix (for Explain requests, which are not cached)

This ensures cache keys are stable and version-aware.

### Fail Mode Behavior

- **fail_closed (default)**: Denies access on PDP errors (more secure)
  - Returns `Allowed=false` with reason "PDP_ERROR_FAIL_CLOSED"
  - For 4xx bad request errors, returns the error instead
- **fail_open**: Allows access on transient/5xx errors (better availability)
  - Returns `Allowed=true` with reason "PDP_ERROR_FAIL_OPEN"
  - For 4xx bad request errors, still returns the error

### Explain Mode

The `Explain()` method requires `ExplainEnabled=true` in the SDK configuration.
Explain requests:
- Include trace information in the response
- Are NOT cached (to avoid storing large trace data)
- Have "explain" suffix in cache key (if caching were enabled)

## Design Principles

1. **Separation of Concerns**: Each package has a single, well-defined responsibility
2. **Dependency Injection**: All dependencies are injected via constructors
3. **Interface-Based Design**: Core functionality is defined via interfaces for testability
4. **Generic Types**: Use of generics where appropriate (e.g., Mapper[T])
5. **Observability First**: Built-in telemetry hooks for monitoring and debugging
6. **Fail-Safe Defaults**: Default to fail_closed for security, require explicit opt-in for fail_open

