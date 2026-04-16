package main

import (
	"fmt"
	"sync"
)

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
	// fmt.Println("\nCorrect way:")
	// var wg2 sync.WaitGroup
	// wg2.Add(2)

	// go func() {
	// 	defer wg2.Done() // Only once
	// 	fmt.Println("Correct goroutine 1")
	// }()

	// go func() {
	// 	defer wg2.Done() // Only once
	// 	fmt.Println("Correct goroutine 2")
	// }()

	// wg2.Wait()
}
