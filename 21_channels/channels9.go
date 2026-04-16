package main

import (
	"fmt"
	"time"
)

// 5. Select Statement - Multiplexing Channels
// Basic Select

func main() {
	ch1 := make(chan string)
	ch2 := make(chan string)

	// Goroutine 1
	go func() {
		time.Sleep(1 * time.Second)
		ch1 <- "from goroutine 1"
	}()

	// Goroutine 2
	go func() {
		time.Sleep(2 * time.Second)
		ch2 <- "from goroutine 2"
	}()

	// Select blocks until one of the cases can proceed
	for i := 0; i < 2; i++ {
		select {
		case msg1 := <-ch1:
			fmt.Println("Received:", msg1)
		case msg2 := <-ch2:
			fmt.Println("Received:", msg2)
		}
	}

	// Select with timeout
	fmt.Println("\nSelect with timeout:")
	ch := make(chan string)

	go func() {
		time.Sleep(3 * time.Second)
		ch <- "result"
	}()

	select {
	case res := <-ch:
		fmt.Println("Got result:", res)
	case <-time.After(2 * time.Second):
		fmt.Println("Timeout! Operation took too long")
	}

	// Default case (non-blocking operations)
	fmt.Println("\nNon-blocking operations:")
	messages := make(chan string)
	// signals := make(chan bool)

	// Non-blocking receive
	select {
	case msg := <-messages:
		fmt.Println("Received message:", msg)
	default:
		fmt.Println("No message received")
	}

	// Non-blocking send
	msg := "hello"
	select {
	case messages <- msg:
		fmt.Println("Sent message:", msg)
	default:
		fmt.Println("No message sent")
	}

	// Multiple cases ready: random selection
	fmt.Println("\nMultiple ready channels:")
	chA := make(chan string)
	chB := make(chan string)

	go func() { chA <- "A" }()
	go func() { chB <- "B" }()

	// Which one gets selected? Go randomly picks
	time.Sleep(100 * time.Millisecond)
	select {
	case msg := <-chA:
		fmt.Println("Got", msg)
	case msg := <-chB:
		fmt.Println("Got", msg)
	}
}
