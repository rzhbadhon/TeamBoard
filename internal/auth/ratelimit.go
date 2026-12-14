package auth

import (
	"sync"
	"time"
)

// Limiter is an in-memory sliding-window rate limiter used for login attempts.
// It is safe for concurrent use.
type Limiter struct {
	mu       sync.Mutex
	attempts map[string][]time.Time
	max      int
	window   time.Duration
	now      func() time.Time
}

// NewLimiter creates a limiter that allows max attempts per window.
func NewLimiter(max int, window time.Duration) *Limiter {
	return &Limiter{
		attempts: make(map[string][]time.Time),
		max:      max,
		window:   window,
		now:      time.Now,
	}
}

// Allowed reports whether another attempt may be made for key. When it is
// not allowed, retryAfter says how long the caller should wait.
func (l *Limiter) Allowed(key string) (allowed bool, retryAfter time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := l.now()
	recent := l.prune(key, now)
	if len(recent) < l.max {
		return true, 0
	}
	oldest := recent[0]
	wait := l.window - now.Sub(oldest)
	if wait < 0 {
		wait = 0
	}
	return false, wait
}

// RecordFailure registers one failed attempt for key.
func (l *Limiter) RecordFailure(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := l.now()
	recent := l.prune(key, now)
	l.attempts[key] = append(recent, now)
}

// Reset forgets all attempts for key (e.g. after a successful login).
func (l *Limiter) Reset(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.attempts, key)
}

// prune removes expired attempts and returns the remaining ones.
// The caller must hold l.mu.
func (l *Limiter) prune(key string, now time.Time) []time.Time {
	recent := l.attempts[key]
	cutoff := now.Add(-l.window)
	kept := recent[:0]
	for _, at := range recent {
		if at.After(cutoff) {
			kept = append(kept, at)
		}
	}
	if len(kept) == 0 {
		delete(l.attempts, key)
		return nil
	}
	l.attempts[key] = kept
	return kept
}
