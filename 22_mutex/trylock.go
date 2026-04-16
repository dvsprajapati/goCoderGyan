// What is TryLock?
// TryLock() is a non-blocking version of Lock().
// It attempts to acquire a mutex but returns immediately with success/failure instead of waiting
// // Method signature
// func (m *Mutex) TryLock() bool

package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	var mu sync.Mutex //Only one goroutine can hold the lock at a time

	// Goroutine 1: Holds lock for 2 seconds
	go func() {
		mu.Lock() // blocks until lock is acquired
		fmt.Println("Goroutine 1: Got lock, holding for 2s")
		time.Sleep(2 * time.Second) // During those 2 seconds, no other goroutine can acquire the mutex.
		mu.Unlock()
		fmt.Println("Goroutine 1: Released lock")
	}()

	// Ensures Goroutine 1 gets the lock first
	// Prevents a race where Goroutine 2 might grab it early
	time.Sleep(100 * time.Millisecond) // Let goroutine 1 acquire lock first

	// Goroutine 2: Tries to get lock
	go func() {
		for i := 1; i <= 5; i++ {
			if mu.TryLock() {
				fmt.Printf("Goroutine 2: Got lock on attempt %d\n", i)
				mu.Unlock()
				return
			}
			fmt.Printf("Goroutine 2: Failed to get lock on attempt %d\n", i)
			time.Sleep(500 * time.Millisecond)
		}
		fmt.Println("Goroutine 2: Giving up after 5 attempts")
	}()

	time.Sleep(3 * time.Second)
	// Prevents main() from exiting
	// If main exits, all goroutines stop immediately
}

// Key idea: TryLock()
// 	TryLock() does not block
// 	It:
// 		Returns true → lock acquired
// 		Returns false → lock busy, continue execution

// Goroutine 1: Got lock, holding for 2s
// Goroutine 2: Failed to get lock on attempt 1
// Goroutine 2: Failed to get lock on attempt 2
// Goroutine 2: Failed to get lock on attempt 3
// Goroutine 2: Failed to get lock on attempt 4
// Goroutine 1: Released lock
// Goroutine 2: Got lock on attempt 5
