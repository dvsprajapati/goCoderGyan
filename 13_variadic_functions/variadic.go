package main

import (
	"fmt"
	"reflect"
)

// The ... (ellipsis) is used in Go to handle variable-length arguments or to unpack slices.

// Here, nums ...int means the function can take any number of int arguments.
func sum(nums ...int) int {
	fmt.Println(reflect.TypeOf(nums))
	fmt.Println(reflect.TypeOf(nums).Kind())

	total := 0
	for _, v := range nums {
		total = total + v
	}
	return total
}

func main() {

	nums := []int{1, 2, 3, 5, 6}
	// Slice Expansion (unpacking a slice):
	result := sum(nums...) // nums...expands the slice into individual arguments.

	fmt.Println(result)
}
