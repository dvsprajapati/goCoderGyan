// 1. Zero Values
// In Go, when you declare a variable without an initial value, it automatically gets a zero value based on its type.

package main

import "fmt"

func main() {
	// Zero values for basic types
	var i int     // 0
	var f float64 // 0.0
	var b bool    // false
	var s string  // "" (empty string)

	// Zero values for composite types
	var arr [3]int        // [0 0 0]
	var slice []int       // nil (not an empty slice)
	var m map[string]int  // nil
	var ch chan int       // nil
	var p *int            // nil
	var iface interface{} // nil

	fmt.Printf("int: %v\n", i)
	fmt.Printf("float: %v\n", f)
	fmt.Printf("bool: %v\n", b)
	fmt.Printf("string: %q\n", s)
	fmt.Printf("array: %v\n", arr)
	fmt.Printf("slice: %v (len=%d, cap=%d)\n", slice, len(slice), cap(slice))
	fmt.Printf("map: %v\n", m)
	fmt.Printf("chan: %v\n", ch)
	fmt.Printf("pointer: %v\n", p)
	fmt.Printf("interface: %v\n", iface)
}
