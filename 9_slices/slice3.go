package main

// 1. append() Operation
// Behavior:
// May or may not create a new underlying array

// Depends on available capacity

import "fmt"

func main() {
	// Case 1: Enough capacity - NO new copy
	s1 := make([]int, 3, 5) // len=3, cap=5
	s1[0], s1[1], s1[2] = 1, 2, 3

	fmt.Printf("address of slice: %v\n", s1)
	fmt.Printf("Before append: %p\n", &s1[0])
	s1 = append(s1, 4)                       // Uses existing capacity
	fmt.Printf("After append: %p\n", &s1[0]) // Same address!

	// Case 2: Not enough capacity - NEW copy
	s2 := make([]int, 3, 3) // len=3, cap=3 (full)
	s2[0], s2[1], s2[2] = 1, 2, 3

	fmt.Printf("\nBefore append address of S2: %p\n", &s2)
	fmt.Printf("\nBefore append address of underlying array: %p\n", &s2[0])
	s2 = append(s2, 4) // Exceeds capacity
	fmt.Printf("\nAfter append address of S2: %p\n", &s2)
	fmt.Printf("After append address of underlying array: %p\n", &s2[0]) // Different address!
}

// Key Rules
// For append():
// 1. If capacity available: Uses same array, may modify other slices sharing it
// 2. If capacity exceeded: Creates new array, original untouched
// 3. Always returns a new slice (value), so you must reassign: s = append(s, x)

// Scenario 1: Enough capacity
// ┌─────────────┐    append(4)    ┌─────────────┐
// │ [1][2][3][ ][ ] │──────────▶│ [1][2][3][4][ ] │
// └─────────────┘              └─────────────┘
//     Same array!                    Same array!

// Scenario 2: Not enough capacity
// ┌─────────────┐    append(4)    ┌─────────────┐
// │ [1][2][3] │   │──────────▶│ [1][2][3][4][ ][ ] │
// └─────────────┘              └─────────────┘
//     Old array                        NEW array!
//     (will be GC'd)
