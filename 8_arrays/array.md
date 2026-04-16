Important Notes
1. [...] only works for arrays, not slices
2. Size must be constant expression for arrays
3. Ellipsis position matters:
    1. [...]int{1,2,3} ✅ Array with implicit size  // Creates an array of 3 integers which is similar to [3]int // Size fixed at compile time // can not assigned new value
    2. []...int{1,2,3} ❌ Invalid
    3. []int{1,2,3} ✅ Slice

Type inference with :=:
    // These all work with :=
    1. a := [3]int{1, 2, 3}    // Array
    2. b := [...]int{1, 2, 3}  // Array (size inferred)
    3. c := []int{1, 2, 3}     // Slice

ARRAY: [...]int{1, 2, 3, 4, 5}
     ┌─────────────────────────┐
     │  [5]int Type            │
     │  Fixed size: 5          │
     │  Stack allocated        │
     │  Value semantics        │
     └─────────────────────────┘

SLICE: []int{1, 2, 3, 4, 5}
     ┌─────────────────────────┐
     │  []int Type             │
     │  Dynamic size           │
     │  Heap allocated         │
     │  Reference semantics    │
     └─────────────────────────┘

Use Arrays when:
    1. Fixed, known size at compile time
    2. You need value semantics (no accidental sharing)
    3. Memory layout is important (e.g., binary formats)
    4. Small, fixed collections

// Good array examples
daysOfWeek := [...]string{"Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"}
rgb := [3]uint8{255, 128, 0}

Use Slices when:
    1. Size varies or unknown
    2. You need to append/remove elements
    3. Passing to functions without copying all data
    4. Most common use case in Go

// Good slice examples
numbers := []int{1, 2, 3, 4, 5}
numbers = append(numbers, 6)  // Can grow

var items []string            // Can be nil
items = append(items, "apple")    


Summary
============================================================
                  ARRAY                    SLICE
============================================================                  
Aspect	        [...]int{1,2,3,4,5}	    []int{1,2,3,4,5}
Type	        Array ([5]int)	        Slice ([]int)
Size	        Fixed (5)	            Dynamic
Memory	        Stack/value	            Heap/reference
Assignment	    Copies values	        Copies reference
Function param	Passed by value	        Passed by reference
Syntax	        Ellipsis before type	Empty brackets

