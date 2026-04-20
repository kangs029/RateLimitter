package ratelimiter

import (
	"sync"
	"time"
)

// RateLimiter implements a sliding window log per user.
type RateLimiter struct {
	maxRequests int
	windowSecs  int64
	mu          sync.Mutex
	windows     map[string][]int64
}

func New(maxRequests int, windowSeconds int64) *RateLimiter {
	return &RateLimiter{
		maxRequests: maxRequests,
		windowSecs:  windowSeconds,
		windows:     make(map[string][]int64),
	}
}

// Allow checks if the user can make a request.
// Returns allowed status and seconds until next slot opens (0 if allowed).
func (r *RateLimiter) Allow(userID string) (bool, int) {
	r.mu.Lock()
	defer r.mu.Unlock()

	now := time.Now().UnixNano()
	windowStart := now - r.windowSecs*int64(time.Second)

	timestamps := r.windows[userID]

	// Evict expired entries
	idx := 0
	for idx < len(timestamps) && timestamps[idx] < windowStart {
		idx++
	}
	timestamps = timestamps[idx:]

	if len(timestamps) >= r.maxRequests {
		r.windows[userID] = timestamps
		retryAfter := int((timestamps[0]+r.windowSecs*int64(time.Second)-now)/int64(time.Second)) + 1
		return false, retryAfter
	}

	r.windows[userID] = append(timestamps, now)
	return true, 0
}
