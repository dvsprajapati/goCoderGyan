// Range creates a COPY of values but SHARES the underlying array.
// The value variable (v) gets a copy of each element, but modifying v does not affect the slice.
// However, you can still modify the slice through indexing (slice[i] = ...).

package main

import "fmt"

func main() {
	sliceA := []int{1, 2, 3, 4, 5, 6}

	fmt.Println("=== SLICE A ===")
	fmt.Printf("sliceA value: %v\n", sliceA)
	fmt.Printf("Address of sliceA variable: %p\n", &sliceA)        // Address of the slice header
	fmt.Printf("Pointer value in sliceA (to array): %p\n", sliceA) // Address slice points to
	fmt.Printf("Address of sliceA[0]: %p\n", &sliceA[0])
	fmt.Printf("Address of sliceA[1]: %p\n", &sliceA[1])
	fmt.Printf("Address of sliceA[2]: %p\n", &sliceA[2])
	fmt.Printf("Address of sliceA[3]: %p\n", &sliceA[3])

	sliceB := sliceA[2:4]

	fmt.Println("\n=== SLICE B ===")
	fmt.Printf("sliceB value: %v\n", sliceB)
	fmt.Printf("Address of sliceB variable: %p\n", &sliceB)        // Different from &sliceA
	fmt.Printf("Pointer value in sliceB (to array): %p\n", sliceB) // Same as &sliceA[2]
	fmt.Printf("Address of sliceB[0]: %p\n", &sliceB[0])           // Same as &sliceA[2]
	fmt.Printf("Address of sliceB[1]: %p\n", &sliceB[1])           // Same as &sliceA[3]

	fmt.Println("\n=== PROOF OF SHARED ARRAY ===")
	fmt.Println("Before modification:")
	fmt.Printf("sliceA[2] = %d, sliceB[0] = %d\n", sliceA[2], sliceB[0])

	// Modify through sliceB
	fmt.Printf("Before modify sliceA value: %v\n", sliceA)
	fmt.Printf("Before modify sliceB value: %v\n", sliceB)
	sliceB[0] = 999
	fmt.Println("\nAfter modifying sliceB[0] = 999:")
	fmt.Printf("sliceA value: %v\n", sliceA)
	fmt.Printf("sliceB value: %v\n", sliceB)
	fmt.Printf("sliceA[2] = %d, sliceB[0] = %d\n", sliceA[2], sliceB[0])
	fmt.Printf("Address of sliceA[2]: %p\n", &sliceA[2])
	fmt.Printf("Address of sliceB[0]: %p\n", &sliceB[0])

	// Modify through sliceA
	sliceA[3] = 888
	fmt.Println("\nAfter modifying sliceA[3] = 888:")
	fmt.Printf("sliceA[3] = %d, sliceB[1] = %d\n", sliceA[3], sliceB[1])
}

// Summary
// Aspect					Behavior					Details
// Index variable			Copy					New variable each iteration
// Value variable			Copy + Reuse			Same memory location reused, contains copy of element
// Slice header				Copied					Length captured at start of loop
// Underlying array			Shared					No copy of array data
// Modifying value var		Does not affect slice	Working with copy
// Modifying slice[i]		Affects original		Direct array access
// Performance				Value types copied		Pointers/interface not dereferenced

// Key Points Illustrated
// 1. Two slice headers at different addresses (0x1000 and 0x1018)
// 2. One shared underlying array at 0x5000
// 3. sliceB.ptr points to sliceA[2] (0x5010)
// 4. Modifications through either slice affect the shared array
// 5. Different capacities: sliceA has cap=6, sliceB has cap=4
// 6. Same memory locations: &sliceA[2] == &sliceB[0]
// 7. This is why Go slices are so efficient - they're just "views" into arrays, not copies of data!
