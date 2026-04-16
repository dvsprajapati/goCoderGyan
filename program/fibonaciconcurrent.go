package main

import (
	"fmt"
	"sync"
)

// Recursive Fibonacci function
func fib(n int) int {
	if n <= 1 {
		return n
	}
	return fib(n-1) + fib(n-2)
}

// Generate Fibonacci numbers concurrently
func generateFibonacci(count int) <-chan int {
	out := make(chan int)
	var wg sync.WaitGroup

	go func() {
		for i := 0; i < count; i++ {
			wg.Add(1)
			go func(n int) {
				defer wg.Done()
				out <- fib(n)
			}(i)
		}
		wg.Wait()
		close(out)
	}()

	return out
}

func main() {
	fmt.Println("Fibonacci Series (Concurrent Generation):")

	results := generateFibonacci(15)
	index := 0
	for num := range results {
		fmt.Printf("fib(%d) = %d\n", index, num)
		index++
	}
}
