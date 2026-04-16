package main

import "fmt"

// 2. Map Dereferencing Examples
// Basic Map Dereferencing

// Maps in Go are reference types, so modifying elements affects the original map. 
// But reassigning the map variable only changes the local reference unless a pointer to the map is used.

func main() {
	m := map[string]int{
		"banana": 5,
		"mango":  3,
	}
	fmt.Println("Before map value \n", m)
	updateMap(&m)
	fmt.Println("after update func map value \n", m)
}

func updateMap(mapPtr *map[string]int) {
	// METHOD 1: Dereference to variable (most common)

	m := *mapPtr
	m["orange"] = 7 // add new key
	m["mango"] = 10 // modify existing key
	delete(m, "banana")

	fmt.Println("Inside func dereferenc to varaible \n", m)

	// METHOD 2: Direct dereference (less readable)
	(*mapPtr)["kiwi"] = 8    // add new key
	(*mapPtr)["orange"] = 15 // modify existing key
	delete(*mapPtr, "mango")

	fmt.Println("Inside func direct dereference \n", m)

	// Method 3 : Replace entire map
	(*mapPtr) = map[string]int{
		"kiwi":   20,
		"grapes": 50,
	}
	fmt.Println("inside func after replace map \n", m)
}
