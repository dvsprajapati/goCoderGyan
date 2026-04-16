// 1. Slice Dereferencing Examples
// Basic Dereferencing

package main

import "fmt"

func main() {

	s := make([]int, 3)
	s[0] = 10
	s[1] = 20
	s[2] = 30
	fmt.Printf("Original Slice %v \n", s)
	updateSlice(&s)
	fmt.Printf("after update Slice %v \n", s)

}

func updateSlice(slicePtr *[]int) {
	// METHOD 1: Dereference to a variable
	slice := *slicePtr // Dereference the pointer
	slice[0] = 40      // Modify through dereferenced variable
	fmt.Printf("inside the derefence Slice %v \n", slice)

	// METHOD 2: Direct dereference in operations
	(*slicePtr)[1] = 50
	fmt.Printf("Inside - after direct dereference: %v\n", *slicePtr)

	// METHOD 3: Append and reassign through pointer
	*slicePtr = append(*slicePtr, 60)
	fmt.Printf("Inside - after append: %v\n", *slicePtr)

}
