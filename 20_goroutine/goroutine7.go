package main

import (
	"fmt"
	"sync"
)

// Pitfall 1: Copying WaitGroup

func main() {

	// WRONG: Passing WaitGroup by value (copy)
	// var wg sync.WaitGroup
	// for i := 1; i <= 3; i++ {
	// 	wg.Add(1)
	// 	go func(id int, wg sync.WaitGroup) { // copy
	// 		defer wg.Done()
	// 		fmt.Printf("Task %d\n", id)
	// 	}(i, wg)
	// }
	// // This will deadlock! WaitGroup counter never reaches 0
	// wg.Wait() // Uncomment to see deadlock

	var wg sync.WaitGroup
	// CORRECT: Pass by pointer
	fmt.Println("\nCorrect way (pass pointer):")
	for i := 1; i <= 3; i++ {
		wg.Add(1)
		go func(id int, wg *sync.WaitGroup) { // pointer
			defer wg.Done()
			fmt.Printf("Task %d\n", id)
		}(i, &wg)
	}
	wg.Wait()
}
