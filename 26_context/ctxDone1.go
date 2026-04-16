package main

import (
	"context"
	"fmt"
	"time"
)

func worker(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			fmt.Println("Worker stopping")
			return
		default:
			fmt.Println("Working...")
			time.Sleep(600 * time.Millisecond)
		}
	}
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	go worker(ctx)

	<-ctx.Done()                // WAIT
	fmt.Println("Main exiting") // AFTER WAIT → shutdown
}
