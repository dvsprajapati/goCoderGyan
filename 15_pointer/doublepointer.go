package main

import "fmt"

func main() {
	x := 10

	var p *int = &x // pointer to x
	pp := &p        // pointer to pointer

	fmt.Println("x:", x)
	fmt.Println("p (address of x):", p)
	fmt.Println("pp (address of p):", pp)

	fmt.Println("*p:", *p)     // value of x
	fmt.Println("**pp:", **pp) // value of x
}

// Access levels
// Expression		Meaning
// p				address of x
// *p				value of x
// pp				address of pointer p
// *pp				pointer p
// **pp				value of x
