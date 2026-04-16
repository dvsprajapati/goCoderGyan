package main

import (
	"fmt"
	"sync"
)

// Pitfall 4: Negative WaitGroup Counter
// This program demonstrates another critical pitfall with sync.WaitGroup: calling Done() more times than Add() increments. Let me explain it in detail:
// The program shows:
// WRONG way: Calling Done() twice for a single goroutine
// CORRECT way: Ensuring exactly one Done() per Add(1)

func main() {
	var wg sync.WaitGroup

	// WRONG: Too many Done() calls
	wg.Add(2)

	go func() {
		defer wg.Done()
		defer wg.Done() // Called twice! PANIC: negative WaitGroup counter
		fmt.Println("Goroutine 1")
	}()

	go func() {
		defer wg.Done()
		fmt.Println("Goroutine 2")
	}()

	// wg.Wait() // Will panic!

	// CORRECT: Each Add needs exactly one Done
	fmt.Println("\nCorrect way:")
	var wg2 sync.WaitGroup
	wg2.Add(2)

	go func() {
		defer wg2.Done() // Only once
		fmt.Println("Correct goroutine 1")
	}()

	go func() {
		defer wg2.Done() // Only once
		fmt.Println("Correct goroutine 2")
	}()

	wg2.Wait()
}

// Key Concepts
// WaitGroup Counter Rules:
// 1. Counter starts at 0
// 2. Add(x) increments by x (can be positive or negative)
// 3. Done() is equivalent to Add(-1)
// 4. Counter must never go below 0 (panics if it does)
// 5. Wait() blocks while counter > 0
