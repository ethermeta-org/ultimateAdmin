package global

import (
	"testing"
	"time"
)

func TestTTLCacheExpirationIncrementAndStop(t *testing.T) {
	c := NewTTLCache(100*time.Millisecond, 10*time.Millisecond)
	defer c.Stop()

	c.Set("counter", 1, 80*time.Millisecond)
	c.Increment("counter", 2)
	v, ok := c.Get("counter")
	if !ok || v != 3 {
		t.Fatalf("counter=%v ok=%v, want 3 true", v, ok)
	}

	c.SetDefault("tok", struct{}{})
	if _, ok := c.Get("tok"); !ok {
		t.Fatal("expected tok present before expiration")
	}

	time.Sleep(130 * time.Millisecond)
	if _, ok := c.Get("counter"); ok {
		t.Fatal("expected counter expired")
	}
	if _, ok := c.Get("tok"); ok {
		t.Fatal("expected tok expired")
	}

	c.mu.RLock()
	remaining := len(c.entries)
	c.mu.RUnlock()
	if remaining != 0 {
		t.Fatalf("expected sweeper to prune expired entries, got %d remaining", remaining)
	}

	// Idempotent Stop must not panic.
	c.Stop()
	c.Stop()
}
