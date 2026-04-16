// Remember: The slice header address (&slice) stays the same, but the underlying array address changes on reallocation!

// When a slice reallocates due to append(), the old underlying array becomes garbage and will be collected by Go's garbage collector (GC). Let me explain in detail:

// What Happens During Reallocation

package main

import (
	"fmt"
	"unsafe"
)

func main() {
	// Create a small slice
	s := make([]int, 2, 3) // len=2, cap=3
	s[0] = 10
	s[1] = 20

	fmt.Println("Initial state:")
	fmt.Printf("Slice: %v, len=%d, cap=%d\n", s, len(s), cap(s))
	fmt.Printf("Slice header address: %p\n", &s)
	fmt.Printf("Underlying array address: %p\n", &s[0])

	// Get the pointer to the underlying array
	oldArrayPtr := unsafe.Pointer(&s[0])

	// Fill capacity
	s = append(s, 30)
	fmt.Println("\nAfter filling capacity:")
	fmt.Printf("Underlying array address: %p\n", &s[0])
	fmt.Printf("Same array? %v\n", unsafe.Pointer(&s[0]) == oldArrayPtr)

	// Force reallocation by exceeding capacity
	s = append(s, 40)
	newArrayPtr := unsafe.Pointer(&s[0])

	fmt.Println("\nAfter reallocation:")
	fmt.Printf("Slice: %v, len=%d, cap=%d\n", s, len(s), cap(s))
	fmt.Printf("New underlying array address: %p\n", &s[0])
	fmt.Printf("Same array? %v\n", newArrayPtr == oldArrayPtr)

	// The old array still exists in memory but is inaccessible
	fmt.Printf("\nOld array pointer: %p\n", oldArrayPtr)
	fmt.Printf("New array pointer: %p\n", newArrayPtr)
}
