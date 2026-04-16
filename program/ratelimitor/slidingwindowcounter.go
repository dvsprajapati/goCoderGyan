// 5. Sliding Window Counter
// Hybrid approach combining fixed window with sliding window accuracy.

package main

import (
	"sync"
	"time"
)

type SlidingWindowCounter struct {
	windowSize    time.Duration
	maxRequests   int
	prevWindow    int
	currentWindow int
	currentStart  time.Time
	mu            sync.Mutex
}

func NewSlidingWindowCounter(windowSize time.Duration, maxRequests int) *SlidingWindowCounter {
	return &SlidingWindowCounter{
		windowSize:   windowSize,
		maxRequests:  maxRequests,
		currentStart: time.Now(),
	}
}

func (sw *SlidingWindowCounter) Allow() bool {
	sw.mu.Lock()
	defer sw.mu.Unlock()

	now := time.Now()
	elapsed := now.Sub(sw.currentStart)

	// If we've moved to a new window
	if elapsed >= sw.windowSize {
		sw.prevWindow = sw.currentWindow
		sw.currentWindow = 0
		sw.currentStart = now
		elapsed = 0
	}

	// Calculate weighted count
	weight := float64(sw.windowSize-elapsed) / float64(sw.windowSize)
	estimatedCount := int(float64(sw.prevWindow)*weight) + sw.currentWindow

	if estimatedCount < sw.maxRequests {
		sw.currentWindow++
		return true
	}
	return false
}
