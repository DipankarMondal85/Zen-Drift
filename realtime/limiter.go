package main

import (
	"sync"
	"time"
)

// limiter is a fixed-window counter per client IP. Small on purpose: a few
// hundred bytes per address, swept as it goes, no goroutines.
type limiter struct {
	mu      sync.Mutex
	hits    map[string]*window
	limit   int
	period  time.Duration
	lastGC  time.Time
	sweptIn int
}

type window struct {
	count int
	reset time.Time
}

func newLimiter(limit int, period time.Duration) *limiter {
	return &limiter{
		hits:   make(map[string]*window),
		limit:  limit,
		period: period,
		lastGC: time.Now(),
	}
}

// allow reports whether this request may proceed, counting it if so.
func (l *limiter) allow(key string) bool {
	now := time.Now()

	l.mu.Lock()
	defer l.mu.Unlock()

	l.sweep(now)

	w, ok := l.hits[key]
	if !ok || now.After(w.reset) {
		l.hits[key] = &window{count: 1, reset: now.Add(l.period)}
		return true
	}
	if w.count >= l.limit {
		return false
	}
	w.count++
	return true
}

// sweep drops expired windows at most once per period, so a flood of distinct
// addresses cannot grow the map without bound.
func (l *limiter) sweep(now time.Time) {
	if now.Sub(l.lastGC) < l.period {
		return
	}
	for key, w := range l.hits {
		if now.After(w.reset) {
			delete(l.hits, key)
		}
	}
	l.lastGC = now
}
