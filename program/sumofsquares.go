// “Given an integer n, compute the sum of squares of the first n natural numbers. Implement the solution using Go routines to demonstrate concurrent computation.”
// for n = 3 then 1*1 + 2 *2 + 3*3 =  1 + 4 + 9 = 14
// for n = 4 then 1*1 + 2 *2 + 3*3  + 4*4 =  1 + 4 + 9 +16 = 30

package main

import (
	"fmt"
)

// worker goroutine to calculate square
func square(num int, ch chan int) {
	ch <- num * num
}

func sumOfSquares(n int) int {
	ch := make(chan int)

	// Launch goroutines
	for i := 1; i <= n; i++ {
		go square(i, ch)
	}

	sum := 0

	// Collect results
	for i := 1; i <= n; i++ {
		sum += <-ch
	}

	return sum
}

func main() {
	n := 4
	result := sumOfSquares(n)
	fmt.Println("Sum of squares:", result)
}
