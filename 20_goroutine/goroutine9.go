package main

import (
	"fmt"
	"sync"
	"time"
)

// Pitfall 3: Forgetting Done()

func main() {
	var wg sync.WaitGroup

	// WRONG: Might forget wg.Done() in complex logic
	// wg.Add(1)
	// go func() {
	// 	if time.Now().Second()%2 == 0 {
	// 		fmt.Println("Even second")
	// 		// Forgot wg.Done() here!
	// 		return
	// 	}
	// 	fmt.Println("Odd second")
	// 	wg.Done()
	// }()

	// wg.Wait() // Deadlock if even second!

	// CORRECT: Always use defer
	fmt.Println("\nCorrect way (use defer):")
	wg.Add(1)
	go func() {
		defer wg.Done() // Always called
		if time.Now().Second()%2 == 0 {
			fmt.Println("Even second")
			return
		}
		fmt.Println("Odd second")
	}()
	wg.Wait()
}

// Real-world Scenarios Where You Might Forget wg.Done():
// 1. Multiple return statements in complex logic
// 2. Error handling with early returns
// 3. Nested loops with break/continue
// 4. Switch statements with fallthrough
// 5. Panic recovery scenarios

// Best Practice Summary:
// 1. Always use defer wg.Done() in goroutines
// 2. Never put wg.Done() calls in conditional branches
// 3. Add()` before starting goroutines
// 4. Use defer for cleanup in general (not just WaitGroup)
// This pattern makes your concurrent code more reliable, maintainable, and less prone to deadlocks.
