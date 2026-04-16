package main

import (
	"fmt"
	"sync"
	"time"
)

// Pattern 2: Mutex with Defer

func main() {
	var mu sync.Mutex
	var sharedValue int

	// GOOD: Using defer
	safeIncrement := func() {
		mu.Lock()
		defer mu.Unlock() // Always unlocks, even if panic occurs

		// Complex logic with multiple return points
		if sharedValue > 100 {
			return // mutex still unlocked by defer
		}

		if time.Now().Second()%2 == 0 {
			sharedValue += 2
			return // mutex still unlocked by defer
		}

		sharedValue++
		// mutex unlocked by defer
	}

	// BAD: Manual unlock (error-prone)
	unsafeIncrement := func() {
		mu.Lock()

		if sharedValue > 100 {
			mu.Unlock() // Must remember to unlock
			return
		}

		if time.Now().Second()%2 == 0 {
			sharedValue += 2
			mu.Unlock() // Must remember to unlock
			return
		}

		sharedValue++
		mu.Unlock() // Must remember to unlock
	}

	var wg sync.WaitGroup

	fmt.Println("Using defer pattern:")
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			safeIncrement()
		}()
	}

	wg.Wait()
	fmt.Printf("Final value: %d\n", sharedValue)

	// Reset
	sharedValue = 0

	fmt.Println("\nUsing manual unlock:")
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			unsafeIncrement()
		}()
	}

	wg.Wait()
	fmt.Printf("Final value: %d\n", sharedValue)

	// Always use defer with mutexes!
}
