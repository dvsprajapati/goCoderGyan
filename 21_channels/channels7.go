package main

import "fmt"

// 3. Channel Direction and Patterns
// Channel Direction

// Function can only send to channel
func sender(ch chan<- int, values []int) {
	for _, v := range values {
		ch <- v
	}
	close(ch) // Only sender should close channel
}

// Function can only receive from channel
func receiver(ch <-chan int) {
	for v := range ch {
		fmt.Println("Received:", v)
	}
}

func processor(in <-chan int, out chan<- int) {
	// Can receive from 'in', send to 'out'
	for v := range in {
		out <- v * 2
	}
	close(out)
}

func main() {
	// Bi-directional channel
	ch1 := make(chan int)

	// Direction is enforced at compile time
	go sender(ch1, []int{1, 2, 3, 4, 5})

	// Pass to receiver (converts to receive-only)
	receiver(ch1)

	// Pipeline pattern
	in := make(chan int, 5)
	out := make(chan int, 5)

	go processor(in, out)

	// Send data
	for i := 1; i <= 5; i++ {
		in <- i
	}
	close(in)

	// Receive processed data
	for i := 1; i <= 5; i++ {
		fmt.Println("Processed:", <-out)
	}
}
