// Common Pitfalls and Best Practices

package main

import "fmt"

func main() {
	// Pitfall 1: Nil slice vs Empty slice in JSON marshaling
	var s1 []int  // marshals to null
	s2 := []int{} // marshals to []

	// Pitfall 2: Nil map assignment
	var m map[string]int
	// m["key"] = 1        // PANIC!

	// Safe way: initialize first
	m = make(map[string]int)
	m["key"] = 1 // Works

	// Pitfall 3: Nil pointer dereference
	var p *int
	// fmt.Println(*p)     // PANIC!

	// Always check
	if p != nil {
		fmt.Println(*p)
	}

	// Pitfall 4: Interface with nil underlying value
	var data interface{}
	var p2 *int
	data = p2 // interface holds nil pointer

	// This is NOT nil interface!
	fmt.Printf("data is nil? %v\n", data == nil) // false!
	fmt.Printf("data value: %v\n", data)         // <nil>

	// Correct way to check
	if data != nil {
		// Check if underlying value is nil
		fmt.Printf("Underlying value is nil? %v\n", data.(*int) == nil)
	}
}
