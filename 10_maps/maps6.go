package main

import "fmt"

// func main() {
// 	m2 := make(map[string]int)
// 	fmt.Printf("Map address: %p\n", &m2)
// 	m2["divyesh"] = 38
// 	m2["nilam"] = 25

// 	fmt.Println("m2:", m2)
// 	updateMap(m2)
// 	fmt.Println("After Update:", m2)
// }

// func updateMap(map2 map[string]int) {
// 	fmt.Printf("update Map address: %p\n", &map2) // // Different variable, same underlying data
// 	map2["rahul"] = 35 // here update because call by reference // // Direct access, no dereferencing needed
// 	map2 = nil
// 	fmt.Println("After Update in map func:", map2) // here address of m2 become nil // This only affects local copy
// }

// we can fix above issue using below example

func main() {
	m2 := make(map[string]int)
	fmt.Printf("Map address: %p\n", &m2)
	m2["divyesh"] = 38
	m2["nilam"] = 25

	fmt.Println(m2)
	updateMap(&m2) // no need to pointer
	fmt.Println("After Update:", m2)
}

func updateMap(map2 *map[string]int) {
	fmt.Printf("Pointer address: %p\n", map2) // Address of the map variable
	fmt.Printf("Pointer value (address it points to): %p\n", *map2)

	(*map2)["rahul"] = 35 // Correct dereferencing syntax
	*map2 = nil           // This WILL affect the original map
}
