package main

import (
	"fmt"
	"sync"
	"time"
)

// 4. Advanced Mutex Techniques
// Mutex with TryLock (Go 1.18+)
func main() {
	var mu sync.Mutex
	var sharedResource int

	// TryLock - non-blocking attempt to acquire lock
	attemptUpdate := func(id int) bool {
		// Try to acquire lock without blocking
		if mu.TryLock() {
			defer mu.Unlock()

			fmt.Printf("Worker %d acquired lock\n", id)
			sharedResource += id
			time.Sleep(100 * time.Millisecond)
			return true
		}

		fmt.Printf("Worker %d could not acquire lock, doing alternative work\n", id)
		time.Sleep(50 * time.Millisecond)
		return false
	}

	var wg sync.WaitGroup

	for i := 1; i <= 5; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			attemptUpdate(id)
		}(i)
	}

	wg.Wait()
	fmt.Printf("Final shared resource value: %d\n", sharedResource)

	// RWMutex with TryRLock
	fmt.Println("\nRWMutex TryRLock:")
	var rwMu sync.RWMutex
	var data string = "initial"

	// Writers
	for i := 1; i <= 3; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			if rwMu.TryLock() {
				defer rwMu.Unlock()
				data = fmt.Sprintf("updated by writer %d", id)
				fmt.Printf("Writer %d updated data\n", id)
				time.Sleep(200 * time.Millisecond)
			} else {
				fmt.Printf("Writer %d could not acquire write lock\n", id)
			}
		}(i)
	}

	// Readers (more likely to succeed)
	for i := 1; i <= 5; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			if rwMu.TryRLock() {
				defer rwMu.RUnlock()
				fmt.Printf("Reader %d read data: %s\n", id, data)
				time.Sleep(100 * time.Millisecond)
			} else {
				fmt.Printf("Reader %d could not acquire read lock\n", id)
			}
		}(i)
	}

	wg.Wait()
}
