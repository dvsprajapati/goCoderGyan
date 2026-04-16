package main

import (
	"fmt"
)

// func main() {

// 	s := make([]int, 0, 5)
// 	// fmt.Printf("Address of s %p\n", &s)
// 	s = append(s, 38, 25)
// 	fmt.Printf("Address of s %p\n", &s)
// 	fmt.Printf("Address of s underlying array %p\n", &s[0])
// 	fmt.Println("s:", s)
// 	updateSlice(s)
// 	fmt.Printf("after update Address of s %p\n", &s)
// 	fmt.Printf("After update %v:", s)
// }

// func updateSlice(slice2 []int) {
// 	fmt.Printf("update Slice2 address: %p\n", &slice2)
//   //pointer to same underlying array
// 	fmt.Printf("update Slice2 value: %p\n", slice2) // Different variable, same underlying data
// 	slice2[0] = 100                                 // Here update because call by reference
// 	fmt.Printf("Address of slice2 underlying array %p\n", &slice2[0])

// 	slice2 = append(slice2, 35) // changes local slice header only
// 	fmt.Printf("after append Address of slice2 underlying array %p\n", &slice2[0])
// 	fmt.Println("After Update in slice func:", slice2)
// 	slice2 = nil // This only affects local copy
// 	fmt.Printf("update Slice2 address: %p\n", &slice2)
// 	fmt.Printf("after nil check update Slice value %p\n", slice2)
// }

// solution

func main() {
	s := make([]int, 0, 5)
	fmt.Printf("1. Main - Address of s variable: %p\n", &s)

	s = append(s, 38, 25)
	fmt.Printf("2. Main - Slice: %v (len=%d, cap=%d)\n", s, len(s), cap(s))
	fmt.Printf("   Underlying array address: %p\n", &s[0])

	// Pass pointer to slice
	updateSliceWithPointer(&s)

	fmt.Printf("\n6. Main - After updateSlice - Slice: %v (len=%d, cap=%d)\n", s, len(s), cap(s))
	fmt.Printf("   Underlying array address: %p\n", &s[0])
}

func updateSliceWithPointer(slicePtr *[]int) {
	fmt.Printf("\n3. updateSlice - Received pointer: %p\n", slicePtr)
	fmt.Printf("   Pointing to slice at: %p\n", *slicePtr)

	// Dereference to work with the slice
	slice := *slicePtr

	if len(slice) > 0 {
		fmt.Printf("   Before modify: slice[0] = %d\n", slice[0])
		slice[0] = 100 // This modifies original
		fmt.Printf("   After modify: slice[0] = %d\n", slice[0])
	}

	fmt.Printf("   Before append: %v len=%d, cap=%d\n", slice, len(slice), cap(slice))

	// Append to the dereferenced slice
	slice = append(slice, 35)

	// CRITICAL: Update the original pointer
	*slicePtr = slice

	fmt.Printf("4. updateSlice - After append - Slice: %v (len=%d, cap=%d)\n",
		*slicePtr, len(*slicePtr), cap(*slicePtr))

	// Check if reallocation happened
	if len(slice) > 0 {
		fmt.Printf("   Underlying array address: %p\n", &(*slicePtr)[0])
	}

	// We can even nil the slice through pointer which cause panic
	// *slicePtr = nil
	// fmt.Printf("5. updateSlice - After nil: %v\n", *slicePtr)
}
