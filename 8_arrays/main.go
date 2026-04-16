package main

import "fmt"

func main() {
	// 1. Array with explicit size
	arr1 := [5]int{1, 2, 3, 4, 5}
	fmt.Printf("Type: %T, Value: %v\n", arr1, arr1) // [5]int

	// 2. Array with compiler-counted size
	arr2 := [...]int{1, 2, 3, 4, 5}
	fmt.Printf("Type: %T, Value: %v\n", arr2, arr2) // [5]int

	// 3. Slice
	slice1 := []int{1, 2, 3, 4, 5}
	fmt.Printf("Type: %T, Value: %v\n", slice1, slice1) // []int

	// 4. Partial initialization
	arr3 := [5]int{1, 2}                // Last 3 elements are 0
	fmt.Println("Partial array:", arr3) // [1 2 0 0 0]

	slice2 := []int{1, 2}                 // Just 2 elements
	fmt.Println("Partial slice:", slice2) // [1 2]

	// 5. Indexed initialization
	arr4 := [5]int{0: 10, 3: 40, 4: 50}
	fmt.Println("Indexed array:", arr4) // [10 0 0 40 50]

	slice3 := []int{0: 10, 3: 40, 4: 50}
	fmt.Println("Indexed slice:", slice3) // [10 0 0 40 50]
}
