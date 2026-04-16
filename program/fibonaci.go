package main

import "fmt"

func main() {

	fib(10)

	//  //Fibonacci — Recursive Version
	// for i := 0; i < 10; i++ {
	// 	fmt.Print(fib(i), " ")
	// }
}

// Iterative (Best Practice)
func fib(n int) {
	a, b := 0, 1
	for i := 0; i < n; i++ {
		fmt.Print(a, " ")
		a, b = b, a+b
	}
}

// Fibonacci — Recursive Version

// func fib(n int) int {
// 	if n <= 1 {
// 		return n
// 	}
// 	return fib(n-1) + fib(n-2)
// }
