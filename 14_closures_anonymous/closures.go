package main

import "fmt"

// What is a Closure?
// A closure is a function that captures variables from its surrounding scope. In Go, functions can be closures when they reference variables from outside their own function body.
// Anonymous function that  helps us to form a closure

func counter() func() int {
	count := 0

	// Closure function
	return func() int {
		count += 1
		return count
	}
}

func main() {
	increment := counter()
	fmt.Println(increment())
	fmt.Println(increment())
	fmt.Println(increment())
}
