package main

import (
	"context"
	"fmt"
	"time"
)

func main() {
	// DEADLINE: Absolute time-based
	// "if current time is 2:29:56 then Cancel at exactly 2:30:00 PM"
	ctx, cancel := context.WithDeadline(context.Background(), time.Now().Add(4*time.Second))
	defer cancel()
	// Will cancel AT the specified time
	// Not relative to when it's called in code
	select {
	case <-time.After(3 * time.Second):
		fmt.Println("Work Completed")
	case <-ctx.Done():
		fmt.Println("Work Canceled due to timeout Deadline")
		fmt.Println(ctx.Err())
	}

}
