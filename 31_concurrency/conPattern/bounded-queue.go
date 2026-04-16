package main

import (
	"fmt"
	"time"
)

func main() {
	queue := make(chan int, 3) // buffer size = 3

	// Consumer
	go func() {
		for v := range queue {
			time.Sleep(500 * time.Millisecond)
			fmt.Println("Consumed:", v)
		}
	}()

	// Producer
	for i := 1; i <= 8; i++ {
		queue <- i // blocks when queue is full -> backpressure
		fmt.Println("Produced:", i)
	}

	close(queue)
	time.Sleep(2 * time.Second)
}

// ✅ Explain: buffer channel acts like bounded queue.
