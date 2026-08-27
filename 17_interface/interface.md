Def: In Go, an interface  is a type that defines a set of method signatures.
any type that implements all the methods defined in the interface is said to satisfy the interface. no explicit declaration needed.

another def: In Go, an interface defines a set of method signatures, and any type that implements those methods automatically satisfies the interface.

What Interfaces Really Are
An interface in Go is a contract that specifies a set of methods. But more fundamentally, it's a data type that can hold any value that implements those methods.


Memory Layout (How Interfaces Work Under the Hood)
An interface value is two words (16 bytes on 64-bit machines):

┌─────────────────────────────────────┐
│         Interface Value             │
├──────────────────┬──────────────────┤
│   Type Pointer   │  Data Pointer    │
│   (itable/type)  │  (actual value)  │
└──────────────────┴──────────────────┘

Understand below example

var x interface{}
fmt.Println(x == nil)

var p1 *int = nil
fmt.Println("p1", p1)

x = p1
fmt.Println("x", x)
fmt.Println(x == nil)

Why fmt.Println(x == nil) // false?
	An interface in Go can be thought of as containing two things:
	interface
	┌──────────────┬──────────────┐
	│    Type      │    Value     │
	└──────────────┴──────────────┘
	var x interface{} // Nothing has been assigned to x.
	x
	┌──────────────┬──────────────┐
	│    nil       │     nil      │
	└──────────────┴──────────────┘
	therfore x == nil // true
	then after we create a nil pointer and assigned to x then Now x is not an empty interface anymore.
	It contains:
		x
	┌──────────────┬──────────────┐
	│    *int      │     nil      │
	└──────────────┴──────────────┘
	The type is *int, even though the value is nil that's why fmt.Println(x == nil) // false

The key rule:
An interface is nil only when BOTH its dynamic type and dynamic value are nil.
| Code                | Interface type | Interface value | `== nil`  |
| ------------------- | -------------- | --------------- | --------- |
| `var x interface{}` | nil            | nil             | ✅ `true`  |
| `x = (*int)(nil)`   | `*int`         | nil             | ❌ `false` |
| `x = 10`            | `int`          | 10              | ❌ `false` |
