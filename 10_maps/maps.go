package main

import "fmt"

// Maps in Go are hash tables (key-value pairs) that provide efficient lookups, inserts, and deletes. They're similar to dictionaries in Python or objects in JavaScript.
// go lang map is not thread safe

func main() {
	// Declaraing and  Initializing an empty map
	//// var m map[keyType]valueType
	var m map[string]int
	fmt.Println(m)

	// creating a map using make
	//// n := make(map[keyType]valueType)
	n := make(map[string]int)
	fmt.Println(n)

	// creating and initialization a map using map literal
	// m := map[keyType]valueType{
	// 	key1: value1,
	// 	key2: value2,
	// }

	population := map[string]int{
		"New York":   84523900,
		"Los Angles": 12563900,
		"Chicago":    24123900,
	}
	fmt.Println("Map created with literal", population)

	// With initial capacity
	// m := make(map[keyType]valueType, initialCapacity)
	scores := make(map[string]int, 5)
	fmt.Println("Map with intial capacity", scores)

	// createing map with slice
	coordinates := map[int][]float64{
		1: {40.1248, 42.8956},
		2: {74.8569, 75.7896},
	}
	fmt.Println("Map with slices", coordinates)

	// creating a map of maps (means nested)
	nested := map[string]map[string]int{
		"person1": {"age": 38, "salary": 350},
		"person2": {"age": 25, "salary": 100},
	}
	fmt.Println("Map with slices", nested)

	// If you want "append-like behavior inside a map", use a slice as value:
	mp := make(map[string][]int)

	mp["a"] = append(mp["a"], 10)
	mp["a"] = append(mp["a"], 20)

	fmt.Println(mp) // map[a:[10 20]]

}
