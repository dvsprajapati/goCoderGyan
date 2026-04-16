package main

import "fmt"

func main() {
	fmt.Println("=== SLICE Dereferencing ===")
	sliceExample()

	fmt.Println("\n=== MAP Dereferencing ===")
	mapExample()
}

func sliceExample() {
	data := []string{"a", "b", "c"}
	var slicePtr *[]string = &data

	// Different ways to dereference:

	// 1. Store dereferenced value
	d1 := *slicePtr
	d1[0] = "modified"
	fmt.Println("Via stored dereference:", d1)

	// 2. Direct dereference in operation
	(*slicePtr)[1] = "direct"
	fmt.Println("Direct dereference:", *slicePtr)

	// 3. Chained operations
	*slicePtr = append(*slicePtr, "new")
	fmt.Println("After append:", *slicePtr)
}

func mapExample() {
	data := map[int]string{1: "one", 2: "two"}
	var mapPtr *map[int]string = &data

	// Different ways to dereference:

	// 1. Store dereferenced value
	m1 := *mapPtr
	m1[3] = "three"
	fmt.Println("Via stored dereference:", m1)

	// 2. Direct dereference in operation
	(*mapPtr)[4] = "four"
	fmt.Println("Direct dereference:", *mapPtr)

	// 3. Delete through dereference
	delete(*mapPtr, 1)
	fmt.Println("After delete:", *mapPtr)
}

// SLICE pointer operations:
// var slicePtr *[]int
// (*slicePtr)[0] = 1      // Direct dereference
// slice := *slicePtr      // Store dereferenced value
// slice[1] = 2            // Use stored value
// *slicePtr = slice       // Update original

// // MAP pointer operations:
// var mapPtr *map[string]int
// (*mapPtr)["key"] = 1    // Direct dereference
// m := *mapPtr            // Store dereferenced value
// m["key2"] = 2           // Use stored value
// *mapPtr = m             // Update original (rarely needed)

// Remember: You need dereferencing (*) when working with pointers, regardless of whether it's a slice, map, or any other type.
// The difference is that you rarely need map pointers in the first place, while slice pointers are more common for append operations.
