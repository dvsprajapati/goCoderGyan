// Full Slice Expression in Go
// The full slice expression in Go has the syntax: slice[low:high:max] (or array[low:high:max]).
// It includes a third index that controls the resulting slice's capacity.
// syntex
// Full slice expression
// slice[low:high:max]
// low:  starting index (inclusive)
// high: ending index (exclusive)
// max:  capacity index (exclusive)

package main

import "fmt"

func main() {
	// Create a slice
	s := []int{10, 20, 30, 40, 50, 60, 70, 80, 90, 100}

	// Regular slice expression
	regular := s[2:6] // [30 40 50 60]
	fmt.Printf("Regular: %v, len=%d, cap=%d\n",
		regular, len(regular), cap(regular))

	// Full slice expression
	full := s[2:6:7] // [30 40 50 60]
	fmt.Printf("Full: %v, len=%d, cap=%d\n",
		full, len(full), cap(full))
}
