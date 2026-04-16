package main

import "fmt"

func main() {
	// Scenario 1: Enough capacity - modifies original
	s1 := make([]int, 2, 3) // [0, 0], cap=3
	s1[0], s1[1] = 1, 2
	tryAppend1(s1)
	fmt.Println("s1:", s1) // [1, 2] or [1, 2, 3]?

	// Scenario 2: Not enough capacity - doesn't modify original
	s2 := make([]int, 2, 2) // [0, 0], cap=2 (full)
	s2[0], s2[1] = 1, 2
	//tryAppend(s2)
	s2 = tryAppend2(s2)
	fmt.Println("s2:", s2) // Always [1, 2]
}

func tryAppend1(s []int) {
	// return append(s, 3) //  // May need new array
	s = append(s, 3) // Local variable only
}

// For Slice - for append return  required
func tryAppend2(s []int) []int {
	return append(s, 3) // May need new array
}

// ==================== Or if we not return then used pointer =================
// package main

// import "fmt"

// func main() {

// 	// Scenario 1
// 	s1 := make([]int, 2, 3)
// 	s1[0], s1[1] = 1, 2

// 	tryAppend(&s1)
// 	fmt.Println("s1:", s1)

// 	// Scenario 2
// 	s2 := make([]int, 2, 2)
// 	s2[0], s2[1] = 1, 2

// 	tryAppend(&s2)
// 	fmt.Println("s2:", s2)
// }

// func tryAppend(s *[]int) {

// 	fmt.Println("Before append:", *s)

// 	// append using pointer
// 	*s = append(*s, 3)

// 	fmt.Println("After append:", *s)
// }

// ===========================================================================================

// For maps - return not required

// func updateMapSafe(m map[string]int) {
//     m["key"] = "value"  // Works
//     // No return needed
// }

// Summary
//===================================================================
// Operation	            Map Behavior	    Slice Behavior
//===================================================================
// Modify existing element	Original modified	Original modified
// Add/append new element	Original modified	❗ May or may not modify original based on capacity
// Reassign to nil	        Local only	        Local only
// Pass to function	    	Reference copied	Header copied, array shared
// Need to return?	            No	            Yes, if using append

// Conclusion
// Your observation is correct - slices and maps behave similarly except for append(). The key insight:
// Maps: map["new"] = value always modifies the original
// Slices: append() only modifies original if capacity available
// This is why the Go proverb exists: "Slices are like pointers to arrays" - they're almost reference types, but append() has special behavior due to potential reallocation.
