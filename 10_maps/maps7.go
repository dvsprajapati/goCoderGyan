package main

import "fmt"

func main() {
	m2 := map[string]int{
		"divyesh": 38,
		"nilam":   25,
	}

	fmt.Printf("Map variable address: %p\n", &m2)
	fmt.Println("Before:", m2)

	updateMap(m2) // Pass map directly (it's a reference type)

	fmt.Println("After:", m2)
}

func updateMap(m map[string]int) {
	// Maps are reference types - no pointer needed
	m["rahul"] = 35
	// Add more operations...
	delete(m, "nilam") // Can delete entries
	m["divyesh"] = 39  // Can update entries
}



// Key Points
// 1. Maps are reference types - no need for pointers in most cases
// 2. Correct dereferencing syntax:
// WRONG
//*map2["rahul"] = 35

// CORRECT
// (*map2)["rahul"] = 35

//3. When to use map pointers:
//When you need to reassign the entire map (map = nil or map = newMap)
//When the function needs to handle nil maps
//Rare edge cases
