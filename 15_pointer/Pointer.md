A pointer in Go is a variable that stores the memory address of another variable.
It lets you directly access and modify the original value without copying it.

Think of it like:
Pointer = “address of a variable”

✅ Why Go Uses Pointers (Important for interviews)

Avoid copying large structs
Modify original data
Improve performance
Used heavily in:
    structs
    methods with receivers
    slices/maps/channels (internally reference types)

✅ Double Pointers in Go (Pointer to Pointer)
A double pointer is a pointer that stores the address of another pointer.    

variable → pointer → double pointer
   x     →   p     →      pp

Type form:
**int   // pointer to pointer to int

✅ Why Double Pointers Are Used in Go
Not very common in daily Go code, but used when:
✔️ 1. You need to modify a pointer inside a function
(meaning — change what the pointer points to)

✅ Interview Answer (Short Version)

A double pointer in Go is a pointer that stores the address of another pointer (**T). It allows indirect modification of both the pointer and the value it references. It’s less common in Go compared to C, but used when we need to modify a pointer itself inside a function.