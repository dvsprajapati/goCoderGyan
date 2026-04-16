package main

import "fmt"

// Important: Maps are References
// In Go, maps are reference types. When you print &m, you are printing the address of the map variable (the pointer/reference), not the address of the underlying map data structure.

func main() {

	m1 := make(map[string]int)

	m2 := m1 // Both point to same underlying data

	fmt.Printf("Address of m1: %p\n", &m1) // Address of m1 variable
	fmt.Printf("Address of m2: %p\n", &m2) // Address of m2 variable (different!)

	//m1["Value"] = 10
	m2["Value"] = 20

	fmt.Printf("value of m1: %v\n", m1)
	fmt.Printf("value of m2: %v\n", m2)
}
