package main

import (
	"fmt"
	"sync"
	"time"
)

// Pattern 2: Fan-Out/Fan-In
// Fan-out: Multiple goroutines read from same channel
// Fan-in: Multiple channels merged into one

func producer(nums ...int) <-chan int {
	out := make(chan int)
	go func() {
		for _, n := range nums {
			out <- n
		}
		close(out)
	}()
	return out
}

func square(in <-chan int) <-chan int {
	out := make(chan int)
	go func() {
		for n := range in {
			out <- n * n
		}
		close(out)
	}()
	return out
}

// Fan-out: Multiple square workers
func fanOut(in <-chan int, numWorkers int) []<-chan int {
	workers := make([]<-chan int, numWorkers)
	for i := 0; i < numWorkers; i++ {
		workers[i] = square(in)
	}
	return workers
}

// Fan-in: Merge multiple channels
func fanIn(channels ...<-chan int) <-chan int {
	var wg sync.WaitGroup
	out := make(chan int)

	// Start goroutine for each input channel
	output := func(c <-chan int) {
		defer wg.Done()
		for n := range c {
			out <- n
		}
	}

	wg.Add(len(channels))
	for _, c := range channels {
		go output(c)
	}

	// Close out when all inputs are closed
	go func() {
		wg.Wait()
		close(out)
	}()

	return out
}

func main() {
	// Generate numbers
	in := producer(1, 2, 3, 4, 5, 6, 7, 8, 9, 10)

	// Fan-out to 3 workers
	workers := fanOut(in, 3)

	// Fan-in results
	results := fanIn(workers...)

	// Consume results
	fmt.Println("Squares:")
	for result := range results {
		fmt.Println(result)
		time.Sleep(100 * time.Millisecond) // Simulate work
	}
}
