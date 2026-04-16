package main

import (
	"context"
	"fmt"
	"time"
)

// Cancelling contexts is essential for managing goroutine lifecycle, preventing goroutine leaks, and implementing timeouts in Go.
// The select statement is crucial when working with contexts because it allows goroutines to handle multiple channel operations simultaneously. Here's why it's essential:
// 1. Non-blocking Context Monitoring => Without select, checking context cancellation would block:
// 2. Multiple Channel Operations => select allows you to handle multiple concurrent events:
// 3. Preventing Goroutine Leaks => Without proper cancellation handling, goroutines can leak:
// 4. Implementing Timeouts => select is essential for timeouts:
// 5. Prioritizing Operations => select helps prioritize which operation to handle first:

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel() // Good practice: always call cancel to release resources

	// Start a goroutine that listens for cancellation
	go work(ctx)
	time.Sleep(1 * time.Second)
	cancel()
	time.Sleep(3 * time.Second)
}

func work(ctx context.Context) {
	select {
	case <-ctx.Done():
		fmt.Println("Work Canceled")
		fmt.Println(ctx.Err())
	case <-time.After(2 * time.Second):
		fmt.Println("Work Complted")
	}
}
