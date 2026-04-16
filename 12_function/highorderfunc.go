package main

import "fmt"

// Higher-order function: takes a function as argument
func withLogging(fn func(string)) func(string) {
	return func(name string) {
		fmt.Println("[START] Processing...")
		fn(name)
		fmt.Println("[END] Processing...")
	}
}

func sayHello(name string) {
	fmt.Printf("Hello, %s!\n", name)
}

func main() {
	// Wrap sayHello with logging behavior
	loggedHello := withLogging(sayHello)
	loggedHello("Alice")

	// Output:
	// [START] Processing...
	// Hello, Alice!
	// [END] Processing...
}
