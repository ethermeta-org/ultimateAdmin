package global

import (
	"sync"
	"time"
)

const (
	defaultCacheTTL             = 24 * time.Hour
	DefaultCacheCleanupInterval = 5 * time.Minute
)

type ttlEntry struct {
	val       any
	expiresAt time.Time
	noExpire  bool
}

// TTLCache provides bounded in-memory key expiration with a stoppable sweeper goroutine.
type TTLCache struct {
	mu         sync.RWMutex
	defaultTTL time.Duration
	entries    map[string]ttlEntry

	stopOnce sync.Once
	stopCh   chan struct{}
	wg       sync.WaitGroup
}

func NewTTLCache(defaultTTL, cleanupInterval time.Duration) *TTLCache {
	if defaultTTL <= 0 {
		defaultTTL = defaultCacheTTL
	}
	c := &TTLCache{
		defaultTTL: defaultTTL,
		entries:    make(map[string]ttlEntry),
		stopCh:     make(chan struct{}),
	}
	if cleanupInterval > 0 {
		c.wg.Add(1)
		go c.sweepLoop(cleanupInterval)
	}
	return c
}

func (c *TTLCache) sweepLoop(interval time.Duration) {
	defer c.wg.Done()
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-c.stopCh:
			return
		case now := <-ticker.C:
			c.deleteExpired(now)
		}
	}
}

func (c *TTLCache) deleteExpired(now time.Time) {
	c.mu.Lock()
	for k, e := range c.entries {
		if !e.noExpire && now.After(e.expiresAt) {
			delete(c.entries, k)
		}
	}
	c.mu.Unlock()
}

func (c *TTLCache) Stop() {
	if c == nil {
		return
	}
	c.stopOnce.Do(func() {
		close(c.stopCh)
	})
	c.wg.Wait()
}

func (c *TTLCache) Get(key string) (any, bool) {
	if c == nil {
		return nil, false
	}
	now := time.Now()
	c.mu.RLock()
	e, ok := c.entries[key]
	c.mu.RUnlock()
	if !ok {
		return nil, false
	}
	if !e.noExpire && now.After(e.expiresAt) {
		return nil, false
	}
	return e.val, true
}

func (c *TTLCache) Set(key string, val any, ttl time.Duration) {
	if c == nil {
		return
	}
	var e ttlEntry
	e.val = val
	switch {
	case ttl < 0:
		e.noExpire = true
	case ttl == 0:
		e.expiresAt = time.Now().Add(c.defaultTTL)
	default:
		e.expiresAt = time.Now().Add(ttl)
	}
	c.mu.Lock()
	c.entries[key] = e
	c.mu.Unlock()
}

func (c *TTLCache) SetDefault(key string, val any) {
	c.Set(key, val, 0)
}

func (c *TTLCache) Increment(key string, delta int) {
	if c == nil {
		return
	}
	now := time.Now()
	c.mu.Lock()
	defer c.mu.Unlock()
	if e, ok := c.entries[key]; ok && (e.noExpire || !now.After(e.expiresAt)) {
		if cur, okInt := e.val.(int); okInt {
			e.val = cur + delta
			c.entries[key] = e
			return
		}
	}
	c.entries[key] = ttlEntry{
		val:       delta,
		expiresAt: now.Add(c.defaultTTL),
	}
}
