// SPDX-License-Identifier: MPL-2.0
// Copyright 2026 Deftly Solutions

package deftly

import (
	"crypto/subtle"
	"sync"
	"time"
)

// ConstantTimeTokenEqual compares two secrets without leaking prefix timing.
func ConstantTimeTokenEqual(a, b string) bool {
	if len(a) == 0 || len(a) != len(b) {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1
}

// ClampSessionTTL bounds session/JWT lifetimes between 5 minutes and 30 days.
func ClampSessionTTL(d time.Duration) time.Duration {
	const (
		minTTL = 5 * time.Minute
		maxTTL = 30 * 24 * time.Hour
	)
	if d < minTTL {
		return minTTL
	}
	if d > maxTTL {
		return maxTTL
	}
	return d
}

// SlidingWindowLimiter provides thread-safe per-key request throttling.
type SlidingWindowLimiter struct {
	mu      sync.Mutex
	max     int
	window  time.Duration
	buckets map[string][]time.Time
}

// NewSlidingWindowLimiter constructs a limiter permitting max requests per window.
func NewSlidingWindowLimiter(max int, window time.Duration) *SlidingWindowLimiter {
	return &SlidingWindowLimiter{
		max:     max,
		window:  window,
		buckets: make(map[string][]time.Time),
	}
}

// Allow records an attempt at now and reports whether it is permitted.
func (l *SlidingWindowLimiter) Allow(key string, now time.Time) (bool, int) {
	l.mu.Lock()
	defer l.mu.Unlock()
	cutoff := now.Add(-l.window)
	orig := l.buckets[key]
	kept := orig[:0]
	for _, ts := range orig {
		if !ts.Before(cutoff) {
			kept = append(kept, ts)
		}
	}
	if len(kept) >= l.max {
		l.buckets[key] = kept
		return false, 0
	}
	kept = append(kept, now)
	l.buckets[key] = kept
	if len(l.buckets) > 4096 {
		l.buckets = make(map[string][]time.Time)
	}
	return true, l.max - len(kept)
}
