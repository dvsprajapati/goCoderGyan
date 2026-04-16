package main

import (
	"context"
	"fmt"
	"time"
)

func main() {
	// TIMEOUT: Duration-based
	// Starts timing WHEN CALLED
	// "Cancel after 2 seconds from now"
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	// The timeout starts counting NOW
	// Will cancel 2 seconds from this moment
	select {
	case <-time.After(3 * time.Second):
		fmt.Println("Work Completed")
	case <-ctx.Done():
		fmt.Println("Work Canceled due to timeout")
		fmt.Println(ctx.Err())
	}

}
