package main

import "fmt"

func main() {
	// Example 1: Append that caller needs to see
	s := []int{1, 2, 3}

	// WRONG: Caller won't see the append
	tryAppend(s)
	fmt.Println("After tryAppend:", s) // [1 2 3] - No change!

	// RIGHT: Use pointer
	appendWithPtr(&s)
	fmt.Println("After appendWithPtr:", s) // [1 2 3 99] - Works!

	// Example 2: Changing slice length/capacity
	resizeSlice(&s, 10) // Need pointer to change capacity
	fmt.Printf("After resize: len=%d, cap=%d, val=%v\n", len(s), cap(s), s)
}

func tryAppend(s []int) {
	s = append(s, 99) // Local header changed, caller's unchanged
}

func appendWithPtr(s *[]int) {
	*s = append(*s, 99) // Modify caller's header
}

func resizeSlice(s *[]int, newCap int) {
	// Create new slice with different capacity
	newSlice := make([]int, len(*s), newCap)
	copy(newSlice, *s)
	*s = newSlice // Update caller's slice
}
