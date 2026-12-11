package auth

import (
	"sync"
	"time"
)

// limiter is a small in-memory attempt limiter for login. It is intentionally
// simple: the service runs as a single instance with one administrator.
type limiter struct {
	mu      sync.Mutex
	entries map[string]*attempt
	limit   int
	window  time.Duration
	now     func() time.Time
}

type attempt struct {
	count   int
	resetAt time.Time
}

func newLimiter(limit int, window time.Duration) *limiter {
	return &limiter{
		entries: map[string]*attempt{},
		limit:   limit,
		window:  window,
		now:     time.Now,
	}
}

// allow records an attempt and reports whether it is within the limit.
func (l *limiter) allow(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	// Opportunistic cleanup so the map cannot grow without bound.
	for k, e := range l.entries {
		if now.After(e.resetAt) {
			delete(l.entries, k)
		}
	}
	e, ok := l.entries[key]
	if !ok || now.After(e.resetAt) {
		l.entries[key] = &attempt{count: 1, resetAt: now.Add(l.window)}
		return true
	}
	e.count++
	return e.count <= l.limit
}

// reset clears a key after a successful login.
func (l *limiter) reset(key string) {
	l.mu.Lock()
	delete(l.entries, key)
	l.mu.Unlock()
}
