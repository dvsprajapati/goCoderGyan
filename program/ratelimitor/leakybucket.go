// 2. Leaky Bucket
// Requests flow out at a constant rate, like water from a leaky bucket.

package main

import (
	"sync"
	"time"
)

type LeakyBucket struct {
	capacity  int
	remaining int
	rate      time.Duration // time between leaks
	lastLeak  time.Time
	mu        sync.Mutex
}

func NewLeakyBucket(capacity int, rate time.Duration) *LeakyBucket {
	return &LeakyBucket{
		capacity:  capacity,
		remaining: capacity,
		rate:      rate,
		lastLeak:  time.Now(),
	}
}

func (lb *LeakyBucket) leak() {
	now := time.Now()
	elapsed := now.Sub(lb.lastLeak)

	// Calculate how many leaks should have happened
	leaks := int(elapsed / lb.rate)
	if leaks > 0 {
		lb.remaining = min(lb.capacity, lb.remaining+leaks)
		lb.lastLeak = now
	}
}

func (lb *LeakyBucket) Allow() bool {
	lb.mu.Lock()
	defer lb.mu.Unlock()

	lb.leak()

	if lb.remaining > 0 {
		lb.remaining--
		return true
	}
	return false
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
