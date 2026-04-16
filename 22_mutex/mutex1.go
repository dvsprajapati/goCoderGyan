package main

import (
	"fmt"
	"sync"
	"time"
)

// Basic Mutex Usage
// sync.Mutex synchronize shared resource between multiple go routine.(When writes are frequent or critical sections are very short)
// sync.RWMutex -- Multiple Readers at the same time,only one writer and no readers during writer (When reads are much more frequent than writes (90%+ reads))

func main() {
	var counter int
	var mu sync.Mutex // Create a mutex

	// Increment counter without mutex (RACE CONDITION)
	fmt.Println("Without mutex (race condition):")
	for i := 0; i < 10; i++ {
		go func() {
			temp := counter
			time.Sleep(1 * time.Millisecond)
			temp++
			counter = temp
		}()
	}

	time.Sleep(100 * time.Millisecond)
	fmt.Printf("Counter (expected 10): %d\n", counter)

	// Reset counter
	counter = 0

	// Increment counter WITH mutex
	fmt.Println("\nWith mutex (safe):")
	for i := 0; i < 10; i++ {
		go func() {
			mu.Lock()         // Acquire lock
			defer mu.Unlock() // Release lock when done

			// Critical section - only one goroutine can execute this at a time
			counter++
		}()
	}

	time.Sleep(100 * time.Millisecond)
	fmt.Printf("Counter (should be 10): %d\n", counter)
}
