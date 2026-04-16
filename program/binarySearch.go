package main

import (
	"fmt"
	"sort"
)

func main() {
	// Unsorted slice
	numbers := []int{42, 15, 7, 30, 22, 10, 38}

	// 1. Create a copy to preserve original unsorted slice
	sortedNumbers := make([]int, len(numbers))
	copy(sortedNumbers, numbers)

	// 2. Sort the copy
	sort.Ints(sortedNumbers)

	// 3. Now you can use binary search
	target := 22
	index := sort.SearchInts(sortedNumbers, target)

	if index < len(sortedNumbers) && sortedNumbers[index] == target {
		fmt.Printf("Found %d at index %d in sorted slice\n", target, index)
		fmt.Printf("Sorted slice: %v\n", sortedNumbers)
		fmt.Printf("Original slice: %v\n", numbers)
	} else {
		fmt.Printf("%d not found\n", target)
	}
}
