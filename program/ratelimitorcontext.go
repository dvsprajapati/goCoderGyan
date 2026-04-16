package main

import (
	"context"
	"fmt"
	"time"
)

func rateLimiter(ctx context.Context, requests <-chan int, limiter <-chan time.Time) {
	for {
		select {
		case <-ctx.Done():
			fmt.Println("rate limiter stopped:", ctx.Err())
			return
		case req, ok := <-requests:
			if !ok {
				fmt.Println("all requests processed")
				return
			}
			<-limiter // wait for permission
			fmt.Println("processed request:", req, "at", time.Now().Format("15:04:05"))
		}
	}
}

func main() {
	requests := make(chan int, 5)

	// send requests
	for i := 1; i <= 5; i++ {
		requests <- i
	}
	close(requests)

	// allows 1 request per second
	limiter := time.Tick(1 * time.Second)
	// context with timeout (auto-cancel after 3 seconds)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	rateLimiter(ctx, requests, limiter)
}
