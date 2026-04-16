package main

import (
	"fmt"
	"time"
)

// 4. Range and Close Patterns
// Range over Channel

func producer(ch chan<- int, count int) {
	for i := 1; i <= count; i++ {
		ch <- i
		time.Sleep(100 * time.Millisecond)
	}
	close(ch) // Important: close channel when done
	fmt.Println("Producer: Channel closed")
}

func main() {
	ch := make(chan int)

	// Start producer
	go producer(ch, 5)

	// Method 1: Range loop (automatically stops when channel closes)
	fmt.Println("Method 1: Range loop")
	for value := range ch {
		fmt.Println("Consumer received:", value)
	}

	// Method 2: Manual check with comma-ok idiom
	fmt.Println("\nMethod 2: Comma-ok idiom")
	ch2 := make(chan string, 3)
	ch2 <- "Hello"
	ch2 <- "World"
	close(ch2)

	for {
		value, ok := <-ch2
		if !ok {
			fmt.Println("Channel closed")
			break
		}
		fmt.Println("Value:", value)
	}

	// Closed channel behavior
	closedCh := make(chan int)
	close(closedCh)

	// Receiving from closed channel
	v, ok := <-closedCh
	fmt.Printf("\nFrom closed channel: value=%v, ok=%v\n", v, ok)

	// Sending to closed channel (PANIC)
	// closedCh <- 5 // panic: send on closed channel
}
