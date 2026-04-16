// 3. Fixed Window Counter
// Requests counted in fixed time windows (e.g., per minute).

package main

import (
	"sync"
	"time"
)

type FixedWindow struct {
	windowSize  time.Duration
	maxRequests int
	requests    map[int64]int
	mu          sync.RWMutex
}

func NewFixedWindow(windowSize time.Duration, maxRequests int) *FixedWindow {
	return &FixedWindow{
		windowSize:  windowSize,
		maxRequests: maxRequests,
		requests:    make(map[int64]int),
	}
}

func (fw *FixedWindow) Allow() bool {
	fw.mu.Lock()
	defer fw.mu.Unlock()

	now := time.Now()
	window := now.Unix() / int64(fw.windowSize.Seconds())

	if fw.requests[window] < fw.maxRequests {
		fw.requests[window]++
		return true
	}
	return false
}

// Cleanup old windows (run periodically)
func (fw *FixedWindow) Cleanup() {
	fw.mu.Lock()
	defer fw.mu.Unlock()

	now := time.Now()
	currentWindow := now.Unix() / int64(fw.windowSize.Seconds())

	for window := range fw.requests {
		if window < currentWindow-1 { // Keep only current and previous window
			delete(fw.requests, window)
		}
	}
}
