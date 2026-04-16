Understanding Slice Internals
A slice is a struct with three fields:

type slice struct {
    ptr    *[]Type  // Pointer to underlying array
    len    int      // Current length (number of elements in slice)
    cap    int      // Capacity (maximum elements before allocation)
}

When you append to a slice:
    If there's enough capacity (cap > len), it uses the same underlying array
    If there's not enough capacity, it creates a new array and copies data

check slice1.go & slice2 file

Memory Reallocation
=> when capacity exceeded:
    -> New array is allocated
    -> elements are copied
    -> old array becomes eligible for GC (Grabage collector)


Important Rules
1. Pass slices to functions that only READ: No pointer needed
2. Pass slices to functions that MODIFY: Return the new slice
3. Use pointers when sharing slice variable across goroutines
4. Pre-allocate capacity when you know approximate size


Comparison Table
================================================================================
Operation	               Slice Behavior	                Map Behavior
================================================================================
Modify existing element	Works without pointer	           Works without pointer
Append/add new element	May need reassignment(or return)   Works without pointer
Change length/capacity	Changes slice header	           Not applicable
Pass to function	    Header copied, array shared	       Reference copied


Key Takeaway
Slices are "reference types" for reading/modifying elements, but not for appending. When you append and capacity is exceeded, a new underlying array is created. To handle this:

1. Always reassign when using append: slice = append(slice, item)
2. Return modified slices from functions
3. Use pointers when you need to modify the slice variable itself across scopes
4. Pre-allocate capacity to avoid frequent reallocations

Remember: The slice header address (&slice) stays the same, but the underlying array address changes on reallocation! 

When a slice reallocates due to append(), the old underlying array becomes garbage and will be collected by Go's garbage collector (GC). Let me explain in detail: check slice2 file


What Happens to Old Data
1. Data is Copied
When reallocation happens:

// Go runtime does something like this internally:
newArray := make([]int, len(oldSlice), newCapacity)
copy(newArray, oldSlice)  // All elements are copied
oldSlice = newArray       // Slice now points to new array

2. Old Array Becomes Garbage
The old array is no longer referenced by any slice, so it becomes eligible for garbage collection.

Before append (capacity 3):
┌─────────────────────┐
│ Slice Header        │
│ ptr → [10][20][  ]  │  ← Underlying array
│ len: 2              │
│ cap: 3              │
└─────────────────────┘

After append (exceeds capacity):
┌─────────────────────┐    ┌─────────────────────┐
│ Slice Header        │    │ OLD ARRAY           │
│ ptr → [10][20][30][40][ ][ ] │    │ [10][20][30]       
│ len: 4              │    │ (Garbage)           │
│ cap: 6              │    └─────────────────────┘
└─────────────────────┘
       ↑
       │
    NEW ARRAY

Key Takeaways
1. Old array becomes garbage when no slices reference it
2. Data is copied to new array during reallocation
3. GC will eventually free the old memory
4. Multiple slices can prevent GC if they share the same array
5. Performance tip: Pre-allocate capacity to avoid copies
6. Memory tip: Use copy() when you need a subset to avoid holding large arrays

<!-- Summary -->

Reallocation Process:
1. New, larger array created
2. All elements copied from old to new array  
3. Slice header updated to point to new array
4. Old array becomes unreachable
5. GC eventually frees old array memory

So yes, the old array address and data still exist in memory temporarily but become unreachable and will be garbage collected. This is why slices are efficient - they only copy data when absolutely necessary (during reallocation).



Summary
================================================================================
Operation	            Map Behavior	    Slice Behavior
================================================================================
Modify existing element	Original modified	Original modified
Add/append new element	Original modified	❗ May or may not modify original (based on capacity)
Reassign to nil	        Local only	        Local only
Pass to function	    Reference copied	Header copied, array shared
Need to return?	            No	            Yes, if using append

Conclusion:
Your observation is correct - slices and maps behave similarly except for append(). The key insight:
Maps: map["new"] = value always modifies the original
Slices: append() only modifies original if capacity available
This is why the Go proverb exists: "Slices are like pointers to arrays" - they're almost reference types, but append() has special behavior due to potential reallocation.

