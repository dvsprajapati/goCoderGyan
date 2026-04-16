package main

import "fmt"

func main() {
	a := []int{1, 2, 3, 4}

	b := a[:2]         // [1,2]
	b = append(b, 100) // [1,2,100]

	fmt.Println(a, b)
	// [1,2,100,4]
	// [1,2,100]
}

// Before append:

// Underlying array: [1, 2, 3, 4]
//                     ↑  ↑
//                     b  b (b references indices 0-1)
// a references entire array

// After append:

// Underlying array: [1, 2, 100, 4]  // Element at index 2 changed from 3 to 100
//                     ↑   ↑
//                     b   b (b now has length 3)
// a still references entire array: [1, 2, 100, 4]

// The actual output would be [1 2 100 4] [1 2 100] because the append modified the shared underlying array.

// This demonstrates how slices in Go share underlying arrays and how append can affect other slices that reference the same array.
