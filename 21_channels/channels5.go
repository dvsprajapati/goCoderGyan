package main

import (
	"fmt"
	"time"
)

// Unbuffered Channels (Synchronous)

func main() {
	// Unbuffered channel = synchronous communication
	ch := make(chan string) // No buffer

	// Sender goroutine
	go func() {
		fmt.Println("Sender: Starting to send...")
		ch <- "Hello" // Blocks until receiver is ready
		fmt.Println("Sender: Message sent!")
	}()

	// Give sender time to start
	time.Sleep(100 * time.Millisecond)

	fmt.Println("Receiver: Starting to receive...")
	msg := <-ch // Blocks until sender is ready
	fmt.Println("Receiver: Received:", msg)

	time.Sleep(100 * time.Millisecond)

	/* Output:
	   Sender: Starting to send...
	   Receiver: Starting to receive...
	   Receiver: Received: Hello
	   Sender: Message sent!
	*/

	// Key insight: Unbuffered channels synchronize goroutines
	// The send operation blocks until a receive happens
	// The receive operation blocks until a send happens
}
