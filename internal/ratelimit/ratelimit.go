// SPDX-FileCopyrightText: Copyright (C) 2026 Motlysuana and motly-auth-api contributors
// SPDX-License-Identifier: AGPL-3.0-only

// Package ratelimit provides a small in-memory token-bucket limiter keyed by string.
package ratelimit

import (
	"sync"
	"time"
)

type bucket struct {
	tokens float64
	last   time.Time
}

// Limiter is a token-bucket rate limiter safe for concurrent use.
type Limiter struct {
	mu      sync.Mutex
	rate    float64 // tokens per second
	burst   float64
	buckets map[string]*bucket
	calls   int
	now     func() time.Time
}

// New creates a limiter allowing perMinute sustained requests per key with the given burst.
func New(perMinute, burst int) *Limiter {
	return &Limiter{
		rate:    float64(perMinute) / 60.0,
		burst:   float64(burst),
		buckets: make(map[string]*bucket),
		now:     time.Now,
	}
}

const maxBuckets = 25_000

// Allow reports whether one more request for key is permitted right now.
func (l *Limiter) Allow(key string) bool {
	if key == "" {
		return false
	}
	l.mu.Lock()
	defer l.mu.Unlock()

	now := l.now()
	l.calls++
	if l.calls%1024 == 0 {
		l.sweepLocked(now)
	}

	b := l.buckets[key]
	if b == nil {
		if len(l.buckets) >= maxBuckets {
			l.sweepLocked(now)
			if len(l.buckets) >= maxBuckets {
				l.evictBatchLocked(maxBuckets / 10)
			}
		}
		b = &bucket{tokens: l.burst, last: now}
		l.buckets[key] = b
	}
	if elapsed := now.Sub(b.last); elapsed > 0 {
		b.tokens += elapsed.Seconds() * l.rate
		if b.tokens > l.burst {
			b.tokens = l.burst
		}
	}
	b.last = now
	if b.tokens < 1 {
		return false
	}
	b.tokens--
	return true
}

func (l *Limiter) evictBatchLocked(limit int) {
	removed := 0
	// Prefer evicting idle/full buckets first so actively throttled keys cannot
	// bypass rate limits by triggering map-capacity eviction.
	for k, b := range l.buckets {
		if b.tokens >= l.burst {
			delete(l.buckets, k)
			removed++
			if removed >= limit {
				return
			}
		}
	}
	for k, b := range l.buckets {
		if b.tokens >= 1 {
			delete(l.buckets, k)
			removed++
			if removed >= limit {
				return
			}
		}
	}
	for k := range l.buckets {
		delete(l.buckets, k)
		removed++
		if removed >= limit {
			return
		}
	}
}

func (l *Limiter) sweepLocked(now time.Time) {
	for k, b := range l.buckets {
		if now.Sub(b.last) > 10*time.Minute {
			delete(l.buckets, k)
		}
	}
}
