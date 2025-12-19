package cache

import (
	"container/list"
	"sync"
	"time"
	
	"github.com/kumarabd/policy-sdk-go/decision"
)

// CacheEventType represents the type of cache event.
type CacheEventType string

const (
	// CacheHit indicates a cache hit
	CacheHit CacheEventType = "hit"
	// CacheMiss indicates a cache miss
	CacheMiss CacheEventType = "miss"
	// CacheEvict indicates an entry was evicted due to size limits
	CacheEvict CacheEventType = "evict"
	// CacheExpire indicates an entry expired due to TTL
	CacheExpire CacheEventType = "expire"
	// CacheInsert indicates a new entry was inserted
	CacheInsert CacheEventType = "insert"
	// CacheDelete indicates an entry was explicitly deleted
	CacheDelete CacheEventType = "delete"
	// CacheClear indicates the cache was cleared
	CacheClear CacheEventType = "clear"
)

// CacheEvent represents an event that occurred in the cache.
// This is used for observability and metrics.
type CacheEvent struct {
	Type CacheEventType
	Key  string
	Size int // Current cache size after the event
}

// entry represents a single cache entry.
type entry struct {
	key        string
	val        decision.EnforcementResult
	expiresAt  time.Time // Zero if TTL is disabled
	insertedAt time.Time
	lastAccess time.Time
}

// Option is a functional option for configuring the LRU cache.
type Option func(*LRUCache)

// WithOnEvent sets a callback function that will be called for cache events.
// This is useful for metrics and observability.
func WithOnEvent(fn func(CacheEvent)) Option {
	return func(c *LRUCache) {
		c.onEvent = fn
	}
}

// WithClock sets a custom clock function for time-based operations.
// This is useful for testing.
func WithClock(fn func() time.Time) Option {
	return func(c *LRUCache) {
		c.clock = fn
	}
}

// LRUCache is a thread-safe, bounded LRU cache with optional TTL support.
// It implements the DecisionCache interface.
type LRUCache struct {
	mu         sync.Mutex
	maxEntries int
	ttl        time.Duration
	ll         *list.List
	items      map[string]*list.Element
	onEvent    func(CacheEvent)
	clock      func() time.Time
}

// NewLRUCache creates a new LRU cache with the given configuration.
//
// Parameters:
//   - maxEntries: Maximum number of entries. If <= 0, defaults to 10000.
//   - ttl: Time-to-live for entries. If 0, TTL is disabled. If < 0, treated as 0 (no TTL).
//   - opts: Optional configuration functions.
func NewLRUCache(maxEntries int, ttl time.Duration, opts ...Option) *LRUCache {
	// Default maxEntries
	if maxEntries <= 0 {
		maxEntries = 10000
	}
	
	// TTL: 0 means disabled, < 0 is treated as 0
	if ttl < 0 {
		ttl = 0
	}
	
	c := &LRUCache{
		maxEntries: maxEntries,
		ttl:        ttl,
		ll:         list.New(),
		items:      make(map[string]*list.Element),
		clock:      time.Now,
	}
	
	// Apply options
	for _, opt := range opts {
		opt(c)
	}
	
	return c
}

// Get retrieves a value from the cache by key.
// Returns the value and true if found and not expired, false otherwise.
// Expired entries are removed lazily during Get operations.
func (c *LRUCache) Get(key string) (decision.EnforcementResult, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	
	elem, ok := c.items[key]
	if !ok {
		c.emitEvent(CacheMiss, key)
		return decision.EnforcementResult{}, false
	}
	
	ent := elem.Value.(*entry)
	now := c.clock()
	
	// Check if expired
	if !ent.expiresAt.IsZero() && now.After(ent.expiresAt) {
		// Remove expired entry
		c.ll.Remove(elem)
		delete(c.items, key)
		c.emitEvent(CacheExpire, key)
		c.emitEvent(CacheMiss, key)
		return decision.EnforcementResult{}, false
	}
	
	// Update last access and move to front (LRU)
	ent.lastAccess = now
	c.ll.MoveToFront(elem)
	
	c.emitEvent(CacheHit, key)
	return ent.val, true
}

// Put stores a value in the cache with the given key.
// If the key already exists, the value is updated and the entry is moved to the front.
// If the cache is full, the least recently used entry is evicted.
func (c *LRUCache) Put(key string, val decision.EnforcementResult) {
	c.mu.Lock()
	defer c.mu.Unlock()
	
	now := c.clock()
	
	// Calculate expiration time
	var expiresAt time.Time
	if c.ttl > 0 {
		expiresAt = now.Add(c.ttl)
	}
	
	// Check if key exists
	if elem, ok := c.items[key]; ok {
		// Update existing entry
		ent := elem.Value.(*entry)
		ent.val = val
		ent.expiresAt = expiresAt
		ent.lastAccess = now
		c.ll.MoveToFront(elem)
		c.emitEvent(CacheInsert, key)
		return
	}
	
	// Insert new entry at front
	ent := &entry{
		key:        key,
		val:        val,
		expiresAt:  expiresAt,
		insertedAt: now,
		lastAccess: now,
	}
	elem := c.ll.PushFront(ent)
	c.items[key] = elem
	c.emitEvent(CacheInsert, key)
	
	// Evict if over capacity
	for c.ll.Len() > c.maxEntries {
		// Remove from back (least recently used)
		back := c.ll.Back()
		if back == nil {
			break
		}
		backEnt := back.Value.(*entry)
		c.ll.Remove(back)
		delete(c.items, backEnt.key)
		c.emitEvent(CacheEvict, backEnt.key)
	}
}

// Delete removes an entry from the cache by key.
// If the key doesn't exist, this is a no-op.
func (c *LRUCache) Delete(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	
	elem, ok := c.items[key]
	if !ok {
		return
	}
	
	c.ll.Remove(elem)
	delete(c.items, key)
	c.emitEvent(CacheDelete, key)
}

// Clear removes all entries from the cache.
func (c *LRUCache) Clear() {
	c.mu.Lock()
	defer c.mu.Unlock()
	
	c.ll = list.New()
	c.items = make(map[string]*list.Element)
	c.emitEvent(CacheClear, "")
}

// Len returns the current number of entries in the cache.
// This is useful for diagnostics and monitoring.
func (c *LRUCache) Len() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	
	return c.ll.Len()
}

// emitEvent emits a cache event if the callback is set.
func (c *LRUCache) emitEvent(eventType CacheEventType, key string) {
	if c.onEvent != nil {
		c.onEvent(CacheEvent{
			Type: eventType,
			Key:  key,
			Size: c.ll.Len(),
		})
	}
}

