// 2. Nil Pointers
// nil is a predeclared identifier representing zero value for pointers, interfaces, maps, slices, channels, and function types.

package main

import "fmt"

func main() {
	// Pointer example
	var p *int     // nil pointer
	fmt.Println(p) // <nil>

	// Trying to use nil pointer causes panic
	// *p = 10     // panic: runtime error

	// Safe way to check
	if p == nil {
		fmt.Println("p is nil, can't use it directly")
		p = new(int) // allocate memory
		*p = 10
	}
	fmt.Println(*p) // 10

	// Interface example
	var err error    // nil interface
	fmt.Println(err) // <nil>

	// Slice example
	var s []int           // nil slice
	fmt.Println(s)        // []
	fmt.Println(s == nil) // true

	// Map example
	var m map[string]int  // nil map
	fmt.Println(m)        // map[]
	fmt.Println(m == nil) // true

	// CAN read from nil map (returns zero value)
	val := m["key"]  // returns 0 (zero value for int)
	fmt.Println(val) // 0

	// CANNOT write to nil map
	// m["key"] = 10      // panic: assignment to entry in nil map

	// interface
	// An interface is nil only when both its dynamic type and dynamic value are nil. for more details under interface.md
	var x interface{}
	fmt.Println(x == nil) // true

	var p1 *int = nil
	x = p1
	fmt.Println(x == nil) // false

}
