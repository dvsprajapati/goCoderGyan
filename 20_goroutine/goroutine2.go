package main

import (
	"fmt"
	"time"
)

func main() {
	// 1. Basic goroutine
	go func() {
		fmt.Println("Hello from goroutine!")
	}()

	// Need to wait or the program might exit
	time.Sleep(100 * time.Millisecond)

	// 2. Multiple goroutines
	for i := 1; i <= 3; i++ {
		go func(id int) {
			fmt.Printf("Goroutine %d started\n", id)
			time.Sleep(time.Duration(id) * 100 * time.Millisecond)
			fmt.Printf("Goroutine %d finished\n", id)
		}(i)
	}

	time.Sleep(1 * time.Second)
	fmt.Println("Main function completed")
}
