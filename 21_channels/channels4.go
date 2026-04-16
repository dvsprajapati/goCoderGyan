package main

import "fmt"

// Basic Channel Operations

func main() {
	// 1. Creating channels
	// Unbuffered channel (synchronous)
	ch1 := make(chan int)

	// Buffered channel (asynchronous, capacity 3)
	ch2 := make(chan string, 3)

	// 2. Sending and receiving
	go func() {
		ch1 <- 42 // Send value to channel
	}()

	value := <-ch1 // Receive value from channel
	fmt.Println("Received:", value)

	// 3. Buffered channel operations
	ch2 <- "Hello"
	ch2 <- "World"
	ch2 <- "!"

	fmt.Println(<-ch2) // "Hello"
	fmt.Println(<-ch2) // "World"
	fmt.Println(<-ch2) // "!"

	// 4. Channel zero value is nil
	var ch3 chan int
	fmt.Println("Zero value channel:", ch3) // nil
	// ch3 <- 5 // This would panic: send on nil channel
}
