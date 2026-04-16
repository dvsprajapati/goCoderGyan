// 2. copy() Operation
// Behavior:
// ALWAYS copies data from source to destination
// Does NOT create new references to source array
// Destination slice keeps its own underlying array

package main

import "fmt"

func main() {
	src := []int{1, 2, 3, 4, 5}
	fmt.Println("src:", src)
	fmt.Printf("src  array address: %p\n", &src)
	fmt.Printf("slice src array start address: %p\n", src)
	fmt.Printf("src underlying array: %p\n", &src[0])

	// Method 1: Copy to new slice
	dest1 := make([]int, len(src))
	fmt.Printf("dest1 array address: %p\n", dest1)
	copy(dest1, src)
	fmt.Println("dest1:", dest1)
	dest1 = append(dest1, 6, 7)
	fmt.Printf("dest1  array address: %p\n", dest1)
	fmt.Printf("dest1 underlying array: %p\n", &dest1[0]) // Different  with src!

	// Method 2: Copy to existing slice
	dest2 := []int{10, 20, 30, 40, 50, 60}
	fmt.Printf("\ndest2 before: %p, value: %v\n", dest2[0], dest2)
	copy(dest2, src)                                             // Only copies first 5 elements
	fmt.Printf("dest2 after: %p, value: %v\n", &dest2[0], dest2) // Same array!

	// Verify independence
	src[0] = 999
	fmt.Println("\nAfter modifying src[0] = 999:")
	fmt.Println("src:", src)     // [999 2 3 4 5]
	fmt.Println("dest1:", dest1) // [1 2 3 4 5] - Unchanged!
	fmt.Println("dest2:", dest2) // [1 2 3 4 5 60] - Unchanged!
}

// For copy():
// 1. Copies minimum of len(src) and len(dest) elements
// 2. Destination keeps its own underlying array
// 3. Source remains completely unchanged
// 4. Returns number of elements copied

// Source:           						Destination:
// ┌─────────────┐    copy()     ┌─────────────┐
// │ [1][2][3][4][5] │──────────▶│ [ ][ ][ ][ ][ ] │→│ [1][2][3][4][5] │
// └─────────────┘              └─────────────┘    └─────────────┘
//    Data copied                    Before               After
//                                                       Different array!
