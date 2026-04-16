import (
	"fmt"
	"time"
)

// Example 3: Rate Limiting with select

func rateLimiter() {
	requests := make(chan int, 5)
	limiter := time.Tick(200 * time.Millisecond) // ⭐ Rate limiter

	// Send requests
	for i := 1; i <= 5; i++ {
		requests <- i
	}
	close(requests)

	// Process with rate limit
	for req := range requests {
		<-limiter // Wait for next tick
		fmt.Println("Processing request", req, time.Now())
	}
}