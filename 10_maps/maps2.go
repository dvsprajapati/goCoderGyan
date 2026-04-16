package main

import (
	"fmt"
)

func main() {

	// Different ways to create maps

	// 1. using make

	studentAge := make(map[string]int)
	studentAge["divyesh"] = 38
	studentAge["Nilam"] = 37
	studentAge["Dhanasvi"] = 5

	fmt.Println(studentAge)

	// to check map length
	fmt.Println("length of map:", len(studentAge))

	// to empty map using clear method
	clear(studentAge)
	fmt.Println("map value:", studentAge)

	// 2. Literal initialization
	colors := map[string]string{
		"red":   "#FF0000",
		"white": "#ffff",
		"black": "#0000",
	}
	fmt.Println(colors)

	// 3. Zero value map (nil map - cannot be used without initialization)
	var nilMap map[string]int //allocate memmory but no intilized
	fmt.Println("Value of nilMap:", nilMap)
	fmt.Println(nilMap == nil)

	// 4.
	m := make(map[string]int)
	fmt.Println("Value of m before assign:", m)
	m["age"] = 35
	fmt.Println("Value of m after asssigne:", m)
	fmt.Println("Value of phone:", m["phone"])

	// Add/Update
	colors["Yellow"] = "#FFFF00"
	colors["red"] = "#FF0011" // overwrite existing

	fmt.Println("Red Hex:", colors["red"])

	// nil map
	var nillMap map[string]int
	fmt.Printf("nilMap address: %p\n", &nillMap)
	fmt.Printf("nilMap value: %v\n", nillMap)

	// Empty map
	emptyMap := map[string]int{}
	fmt.Printf("emptyMap address: %p\n", &emptyMap)
	fmt.Printf("emptyMap value: %v\n", emptyMap)

	// Map literal
	literalMap := map[string]int{"x": 10, "y": 20}
	fmt.Printf("literalMap address: %p\n", &literalMap)
	fmt.Printf("literalMap value: %v\n", literalMap)

	// Nil map
	var nilMap1 map[string]int
	// intilized Nil map
	nilMap1 = make(map[string]int)
	// nilMap := map[string]int{}  // Alternative Initialization

	nilMap1["a"] = 10
	nilMap1["b"] = 20

	fmt.Println(nilMap1)
}
