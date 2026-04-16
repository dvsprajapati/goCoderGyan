// Using go run -race for Race Condition Detection
// What is -race Flag?
// The -race flag enables Go's built-in race detector, which finds data races in concurrent programs.
// A data race occurs when two goroutines access the same variable concurrently and at least one of the accesses is a write.

// 1. Simple Example with Race Condition
// go run -race main.go used command -race to check any race condition arise or not.

// main.go
package main

import (
	"fmt"
	"sync"
)

func main() {
	var counter int64
	var wg sync.WaitGroup

	// Launch 10 goroutines
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 10000; j++ {
				counter++ // RACE CONDITION!
				// we can use atomic or mutex to manage concurrency
				// atomic.AddInt64(&counter, 1)
			}
		}()
	}

	wg.Wait()
	fmt.Printf("Final counter: %d (Expected: 10000)\n", counter)
}
