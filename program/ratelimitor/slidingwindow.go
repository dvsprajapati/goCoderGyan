// 4. Sliding Window Log
// More accurate than fixed window - tracks timestamps of requests.

// This program implements a Sliding Window Log Rate Limiter in Go.
// A rate limiter controls how many requests are allowed in a given time period to protect systems from overload.

// Example:
// 1. API gateway
// 2. Login endpoint protection
// 3. Prevent abuse / DDoS
// 4. Control request burst from clients

package main

import (
	"fmt"
	"sync"
	"time"
)

// size = 10s
// maxRequests = 5

// logs = [
//   12:00:01
//   12:00:03
//   12:00:05
// ]

type SlidingWindowLog struct {
	size        time.Duration // window duration (example: 10 seconds)
	maxRequests int           // maximum requests allowed
	logs        []time.Time   // timestamps of previous requests
	mu          sync.Mutex    // mutex to make it goroutine safe
}

// limiter := NewSlidingWindowLog(10*time.Second, 5)
// Max 5 requests per 10 seconds
func NewSlidingWindowLog(size time.Duration, maxRequests int) *SlidingWindowLog {
	return &SlidingWindowLog{
		size:        size,
		maxRequests: maxRequests,
		logs:        make([]time.Time, 0),
	}
}

func (sw *SlidingWindowLog) Allow() bool {
	sw.mu.Lock()
	defer sw.mu.Unlock()

	now := time.Now()
	windowStart := now.Add(-sw.size)

	// now = 12:00:10
	// size = 10 seconds
	// windowStart = 12:00:00
	// So the valid window is 12:00:00 → 12:00:10

	// Remove old logs
	i := 0
	for ; i < len(sw.logs); i++ {
		if sw.logs[i].After(windowStart) {
			break
		}
	}
	sw.logs = sw.logs[i:]
	fmt.Println(sw.logs)

	// Before cleanup:
	// logs = [
	// 	11:59:50
	// 	11:59:55
	// 	12:00:01
	// 	12:00:03
	// ]
	// Window start = 12:00:00
	// After cleanup:
	// logs = [
	// 	12:00:01
	// 	12:00:03
	// ]

	// Check if under limit
	if len(sw.logs) < sw.maxRequests {
		sw.logs = append(sw.logs, now)
		return true
	}
	// logs = [12:00:01, 12:00:03]
	// count = 2
	// maxRequests = 5
	// Since 2 < 5 → allow.
	// logs = [
	// 	12:00:01
	// 	12:00:03
	// 	12:00:10
	// ]

	return false
}

func main() {
	// Allow max 5 requests per 10 seconds
	limiter := NewSlidingWindowLog(10*time.Second, 5)

	for i := 1; i <= 10; i++ {
		if limiter.Allow() {
			fmt.Printf("Request %d: Allowed\n", i)
		} else {
			fmt.Printf("Request %d: Denied (Rate Limited)\n", i)
		}
		time.Sleep(1 * time.Second)
	}
}
