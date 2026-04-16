package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	var wg sync.WaitGroup
	// Method 1: Add() before each goroutine
	fmt.Println("Method 1: Add before each goroutine")
	for i := 1; i <= 3; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			fmt.Printf("Task %d\n", id)
		}(i)
	}
	wg.Wait()

	// Method 2: Add() with total count
	fmt.Println("\nMethod 2: Add with total count")
	wg.Add(3)
	for i := 4; i <= 6; i++ {
		go func(id int) {
			defer wg.Done()
			fmt.Printf("Task %d\n", id)
		}(i)
	}
	wg.Wait()

	// Method 3: Nested WaitGroups
	fmt.Println("\nMethod 3: Nested WaitGroups")
	var outerwg, innerwg sync.WaitGroup
	for i := 1; i <= 2; i++ {
		outerwg.Add(1)
		go func(groupID int) {
			defer outerwg.Done()
			fmt.Printf("Group %d starting\n", groupID)

			// Start inner goroutines
			for j := 1; j <= 3; j++ {
				innerwg.Add(1)
				go func(taskID int) {
					defer innerwg.Done()
					time.Sleep(100 * time.Millisecond)
					fmt.Printf("  Group %d, Task %d\n", groupID, taskID)
				}(j)
			}
			innerwg.Wait() // Wait for all inner goroutines
			fmt.Printf("Group %d completed\n", groupID)
		}(i)
		outerwg.Wait()
	}
	fmt.Println("All Groups Completed")
}
