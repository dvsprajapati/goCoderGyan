// 1. Token Bucket
// Most common algorithm - tokens are added at a fixed rate, requests consume tokens.

// => API Rate Limiting (Most Common)
// 	-> Limit requests per user/IP
// 	-> Prevent abuse / DDoS
// 	-> Example:
// 		* Allow 10 requests/sec
// 		* Burst up to 20 requests
// 	👉 Used in:
// 		* Microservices
// 		* Public APIs (like payment, auth)

package main

import (
	"fmt"
	"sync"
	"time"
)

type TokenBucket struct {
	rate       int64     // tokens added per second
	capacity   int64     // maximum bucket size
	tokens     int64     // current tokens
	lastRefill time.Time // last refill timestamp
	mu         sync.Mutex
}

func NewTokenBucket(rate, capacity int64) *TokenBucket {
	return &TokenBucket{
		rate:       rate,
		capacity:   capacity,
		tokens:     capacity,
		lastRefill: time.Now(),
	}
}

func (tb *TokenBucket) refill() {
	now := time.Now()
	duration := now.Sub(tb.lastRefill).Seconds()
	tokensToAdd := int64(duration) * tb.rate

	if tokensToAdd > 0 {
		tb.tokens = min(tb.tokens+tokensToAdd, tb.capacity)
		tb.lastRefill = now
	}
}

func (tb *TokenBucket) Allow() bool {
	tb.mu.Lock()
	defer tb.mu.Unlock()

	tb.refill()

	if tb.tokens > 0 {
		tb.tokens--
		return true
	}
	return false
}

// func min(a, b int64) int64 {
// 	if a < b {
// 		return a
// 	}
// 	return b
// }

// Example usage
func main() {
	bucket := NewTokenBucket(2, 5) // 2 tokens/sec, capacity 5

	for i := 1; i <= 10; i++ {
		if bucket.Allow() {
			fmt.Printf("Request %d: Allowed\n", i)
		} else {
			fmt.Printf("Request %d: Rate Limited\n", i)
		}
		time.Sleep(300 * time.Millisecond)
	}
}
