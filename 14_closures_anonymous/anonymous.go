package main

import "fmt"

func main() {
	// Anonymous function assigned to variable
	add := func(a, b int) int {
		return a + b
	}

	fmt.Println("Anonymous function result:", add(5, 3))

	// Immediately invoked function expression (IIFE)
	result := func(a, b int) int {
		return a * b
	}(4, 5)

	fmt.Println("IIFE result:", result)

}
