package main

import (
	"fmt"
	"sync"
	"time"
)

// This Go program demonstrates the correct and incorrect ways to use sync.WaitGroup for synchronizing goroutines. Let me break it down:
// Overview
// The program shows two different approaches to using sync.WaitGroup:
// WRONG way: Adding to the WaitGroup after starting the goroutine
// CORRECT way: Adding to the WaitGroup before starting the goroutine

func main() {
	var wg sync.WaitGroup

	// Why it's wrong:
	// wg.Add(1) is called inside the goroutine, 100ms after it starts
	// If wg.Wait() were uncommented, the main function might:
	// 	1. Reach wg.Wait() before the goroutine calls wg.Add(1)
	// 	2. See the WaitGroup counter as 0
	// 	3. Exit immediately, potentially before the goroutine finishes
	// Race condition: The main goroutine and the worker goroutine are racing

	// WRONG: Adding after Wait() is called
	go func() {
		time.Sleep(100 * time.Millisecond)
		wg.Add(1) // Too late!
		defer wg.Done()
		fmt.Println("Late goroutine")
	}()
	// wg.Wait() // Might exit before late goroutine

	// Why it's correct:
	// 1. wg.Add(1) is called before starting the goroutine
	// 2. This increments the WaitGroup counter to 1
	// 3. The goroutine uses defer wg.Done() to ensure counter decrements when it exits
	// 4. wg.Wait() blocks until counter reaches 0

	// CORRECT: Add before starting goroutine
	fmt.Println("\nCorrect way:")
	wg.Add(1) // Add before
	go func() {
		defer wg.Done()
		time.Sleep(100 * time.Millisecond)
		fmt.Println("Proper goroutine")
	}()
	wg.Wait()
}

// Key Concepts
// sync.WaitGroup Methods:
// Add(delta int): Increments/decrements the counter
// Done(): Decrements counter by 1 (equivalent to Add(-1))
// Wait(): Blocks until counter reaches 0

// Best Practices:
// 1. Always call Add() before starting goroutines
// 2. Use defer wg.Done() in goroutines to ensure cleanup
// 3. Call Add() in the main goroutine, not in worker goroutines
