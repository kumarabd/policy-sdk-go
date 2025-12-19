package main

import (
	"context"
	"fmt"
	"os"
	"time"
	
	"github.com/kumarabd/policy-sdk-go/cache"
	"github.com/kumarabd/policy-sdk-go/client"
	"github.com/kumarabd/policy-sdk-go/config"
	"github.com/kumarabd/policy-sdk-go/policy"
	"github.com/kumarabd/policy-sdk-go/runtime"
	"github.com/kumarabd/policy-sdk-go/runtime/version"
	"github.com/kumarabd/policy-sdk-go/telemetry"
)

// This example demonstrates how to build and use the PEP SDK.
// It shows:
// - Building an HTTP PDP client
// - Building a cached version provider
// - Building an LRU decision cache
// - Creating and using the SDK runtime
func main() {
	// 1. Create SDK configuration
	cfg := config.Default()
	cfg.DefaultTenant = "tenant-123"
	cfg.FailMode = "fail_closed"
	cfg.ExplainEnabled = true
	cfg.CacheMaxEntries = 50000
	cfg.CacheTTL = 30 * time.Second
	cfg.VersionRefreshInterval = 2 * time.Second
	
	// 2. Build HTTP PDP client
	pdpClient := client.NewHTTPClient(client.HTTPClientConfig{
		BaseURL:      "http://localhost:8500",
		EvaluatePath: "/api/v1/evaluate",
		Timeout:      10 * time.Second,
		StaticHeaders: map[string]string{
			// Add Authorization header if needed
			// "Authorization": "Bearer <token>",
		},
	})
	
	// 3. Build version provider (HTTP + cached)
	httpVersionProvider := version.NewHTTPProvider(version.HTTPProviderConfig{
		BaseURL: "http://localhost:8500",
		Path:    "/api/v1/revisions/current",
		Timeout: 5 * time.Second,
	})
	cachedVersionProvider := version.NewCachedProvider(httpVersionProvider, cfg.VersionRefreshInterval)
	
	// 4. Build decision cache
	decisionCache := cache.NewLRUCache(
		cfg.CacheMaxEntries,
		cfg.CacheTTL,
		cache.WithOnEvent(func(event cache.CacheEvent) {
			// Optional: emit metrics for cache events
			fmt.Printf("Cache event: %s (key: %s, size: %d)\n", event.Type, event.Key, event.Size)
		}),
	)
	
	// 5. Build telemetry (JSON logger)
	logger := telemetry.NewJSONLogger(os.Stdout, "info")
	
	// 6. Create SDK instance
	sdk := runtime.New(
		cfg,
		pdpClient,
		decisionCache,
		logger,
		runtime.WithVersionProvider(cachedVersionProvider),
	)
	
	// 7. Create a policy request
	req := policy.PolicyRequest{
		Subject: policy.EntityRef{
			ID:   "user-123",
			Type: "user",
			Attributes: map[string]string{
				"department": "engineering",
			},
		},
		Object: policy.EntityRef{
			ID:   "resource-456",
			Type: "resource",
			Attributes: map[string]string{
				"environment": "production",
			},
		},
		Action: "read",
		Context: map[string]interface{}{
			"ip": "192.168.1.1",
		},
	}
	
	// 8. Add tenant to context
	ctx := policy.WithTenant(context.Background(), "tenant-123")
	
	// 9. Make a policy decision
	result, err := sdk.Decide(ctx, req)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}
	
	// 10. Use the result
	fmt.Printf("Decision: %s\n", result.Reason)
	fmt.Printf("Allowed: %v\n", result.Allowed)
	fmt.Printf("Version ID: %s\n", result.VersionID)
	if result.CacheInfo != nil {
		fmt.Printf("Cache Hit: %v\n", result.CacheInfo.Hit)
	}
	
	// 11. Example: Explain (if enabled)
	if cfg.ExplainEnabled {
		explainResult, err := sdk.Explain(ctx, req)
		if err != nil {
			fmt.Printf("Explain error: %v\n", err)
		} else {
			fmt.Printf("Explain decision: %s\n", explainResult.Reason)
			if explainResult.Trace != nil {
				fmt.Printf("Trace available: %v\n", len(explainResult.Trace) > 0)
			}
		}
	}
}

