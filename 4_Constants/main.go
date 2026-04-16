package main

import "fmt"

// const age = 30

var address string = "Vadodara"

func main() {
	const name string = "golang"
	fmt.Println(address)

	// give error not assigned new value
	// name = "Javascript"

	// multiple const defined
	const (
		host = "localhost"
		port = 5000
	)
}
