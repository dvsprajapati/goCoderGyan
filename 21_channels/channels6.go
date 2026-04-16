package main

import (
	"fmt"
	"time"
)

// Buffered Channels (Asynchronous)

func main() {
	// Buffered channel = asynchronous with capacity
	ch := make(chan string, 2) // Buffer size 2

	// Sender can send without blocking until buffer is full
	ch <- "Message 1"
	ch <- "Message 2"
	fmt.Println("Sent two messages without blocking")

	// Third send would block (buffer is full)
	go func() {
		ch <- "Message 3"
		fmt.Println("Third message sent (after buffer space freed)")
	}()

	// Receive messages (free up buffer space)
	// time.Sleep(100 * time.Millisecond)
	fmt.Println("Received:", <-ch) // Message 1
	fmt.Println("Received:", <-ch) // Message 2

	// Now buffer has space, third send can proceed
	time.Sleep(100 * time.Millisecond)
	fmt.Println("Received:", <-ch) // Message 3

	// Buffered channel behavior:
	// - Send blocks only when buffer is full
	// - Receive blocks only when buffer is empty
	// - Acts like a FIFO queue
}
