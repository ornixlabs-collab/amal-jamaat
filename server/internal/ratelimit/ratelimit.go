// Package ratelimit counts requests per key in fixed windows, in memory
// only. Nothing is ever written to disk, and keys are account ids or a
// fixed name, never an IP address.
package ratelimit

import (
	"sync"
	"time"
)

// Limiter allows a number of requests per key in each window.
type Limiter struct {
	mu     sync.Mutex
	limit  int
	window time.Duration
	now    func() time.Time
	start  time.Time
	counts map[string]int
}

// New makes a Limiter. now is the clock, so tests can move time.
func New(limit int, window time.Duration, now func() time.Time) *Limiter {
	return &Limiter{limit: limit, window: window, now: now, counts: map[string]int{}}
}

// Allow counts one request for key. When the key is over its limit it
// returns false and how long until the window ends.
func (l *Limiter) Allow(key string) (bool, time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	if now.Sub(l.start) >= l.window || now.Before(l.start) {
		// A new window: forget every count from the last one.
		l.start = now.Truncate(l.window)
		clear(l.counts)
	}
	if l.counts[key] >= l.limit {
		return false, l.start.Add(l.window).Sub(now)
	}
	l.counts[key]++
	return true, 0
}

// Len reports how many keys the current window holds.
func (l *Limiter) Len() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return len(l.counts)
}
