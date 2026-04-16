// slice is also reference type but when we append data its address change then how to manage address

// Remember: The slice header address (&slice) stays the same, but the underlying array address changes on reallocation!
package main

import "fmt"

func main() {
	// Create a slice
	s := make([]int, 2, 3) // len=2, cap=3
	s[0] = 10
	s[1] = 20

	fmt.Printf("Initial slice: %v\n", s)
	fmt.Printf("Slice header address: %p\n", &s)
	fmt.Printf("Slice underlying array address: %p\n", s)
	fmt.Printf("Underlying array address: %p\n", &s[0])

	// Append when capacity is enough
	s = append(s, 30)
	fmt.Println("\nAfter first append (enough capacity):")
	fmt.Printf("Slice: %v, len=%d, cap=%d\n", s, len(s), cap(s))
	fmt.Printf("Slice header address: %p\n", &s)
	fmt.Printf("Slice underlying array address: %p\n", s) // Same
	fmt.Printf("Underlying array address: %p\n", &s[0])   // Same

	// Append when capacity is NOT enough
	s = append(s, 40)
	fmt.Println("\nAfter second append (capacity exceeded):")
	fmt.Printf("Slice: %v, len=%d, cap=%d\n", s, len(s), cap(s))
	fmt.Printf("Slice header address: %p\n", &s)
	fmt.Printf("Slice underlying array address: %p\n", s) // Same
	fmt.Printf("Underlying array address: %p\n", &s[0])   // DIFFERENT!

	// Use Pointers to Slices (Common Pattern)
	fmt.Printf("\n====Using Pointer Underlying array address not changed====\n")

	var s1 = make([]int, 2, 3) // len=2, cap=3
	s1[0] = 10
	s1[1] = 20
	fmt.Printf("\nInitial slice: %v\n", s1)
	fmt.Printf("Slice header address: %p\n", &s1)
	fmt.Printf("Slice underlying array address: %p\n", s1)
	fmt.Printf("Underlying array address: %p\n", &s1[0])

	appendToSlice(&s1, 1, 2, 3)
	fmt.Println("\nAfter append :")
	fmt.Printf("Slice: %v, len=%d, cap=%d\n", s, len(s1), cap(s1))
	fmt.Printf("Slice header address: %p\n", &s1)
	fmt.Printf("Slice underlying array address: %p\n", s1) // Same
	fmt.Printf("Underlying array address: %p\n", &s1[0])   // Same

	// Remember: The slice header address (&slice) stays the same, but the underlying array address changes on reallocation!
}

func appendToSlice(s *[]int, values ...int) {
	*s = append(*s, values...)
}
