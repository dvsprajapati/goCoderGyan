package main

import "fmt"

func main() {
	// Initialize slice
	numbers := make([]int, 0, 5)
	numbers = append(numbers, 10, 20, 30)

	fmt.Printf("Before: %v (len=%d, cap=%d)\n", numbers, len(numbers), cap(numbers))

	// Pass pointer
	modifySliceCompletely(&numbers)

	fmt.Printf("After: %v (len=%d, cap=%d)\n", numbers, len(numbers), cap(numbers))
}

func modifySliceCompletely(slicePtr *[]int) {
	if slicePtr == nil {
		return
	}

	// Step 1: Dereference once for convenience
	s := *slicePtr

	// Modify existing elements
	for i := range s {
		s[i] = s[i] * 10
	}

	// Append new elements
	s = append(s, 400, 500)

	// Reslice
	s = s[1:4] // Take elements 1-3

	// Update original through pointer
	*slicePtr = s

	// Can still modify through pointer
	(*slicePtr)[0] = 999
}
