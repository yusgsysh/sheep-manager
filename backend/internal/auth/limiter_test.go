package auth

import (
	"fmt"
	"testing"
	"time"
)

func TestLimiterIsBoundedWithUniqueKeys(t *testing.T) {
	limiter := newLimiter(10, 5*time.Minute)
	limiter.now = func() time.Time { return time.Unix(1_700_000_000, 0) }
	allowed := 0
	for i := range limiter.maxEntries + 100 {
		if limiter.allow(fmt.Sprintf("client-%d", i)) {
			allowed++
		}
	}
	if allowed != limiter.maxEntries {
		t.Fatalf("allowed = %d, want %d", allowed, limiter.maxEntries)
	}
	if len(limiter.entries) > limiter.maxEntries {
		t.Fatalf("limiter entries = %d, want <= %d", len(limiter.entries), limiter.maxEntries)
	}
}
