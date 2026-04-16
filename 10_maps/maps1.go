package main

import (
	"fmt"
	"maps"
)

func main() {

	m := make(map[string]int)
	m["key"] = 42

	fmt.Printf("Map address: %p\n", &m)
	fmt.Printf("Map value: %v\n", m)

	details := make(map[string]string)
	// Alternative: details := map[string]string{}

	details["fname"] = "Divyesh"
	details["lname"] = "Prajapati"

	fmt.Println(details)
	fmt.Println(details["fname"])
	fmt.Println(details["age"]) // empty string

	details["age"] = "38"

	// Check if key exists
	detail, ok := details["fname"]

	if ok {
		fmt.Println("Name is:", detail)
	} else {
		fmt.Println("Name is not exist", detail)
	}

	// delete entry from map
	fmt.Println("Before Delete:", details)
	delete(details, "age")
	fmt.Println("After Delete:", details)

	// Length
	fmt.Println("Number of entries:", len(details))

	// copy map
	copyMap := details
	copyMap["address"] = "Vadodara"
	fmt.Println("copy map", copyMap)
	fmt.Println("copy details", details) // by reference update details

	// iterate
	for key, val := range details {
		fmt.Printf("key: %s and value: %s \n", key, val)
	}

	clear(details)
	fmt.Println("Clear map::", details)

	// compare maps
	m1 := map[string]int{"price": 40, "phones": 2}
	m2 := map[string]int{"price": 40, "phones": 2}

	fmt.Println("Map is equal:", maps.Equal(m1, m2))

	// copy in map
	original := map[string]int{
		"apple":  5,
		"banana": 8,
		"orange": 4,
	}

	// shallow copy using assignment
	shallowCopy := original
	fmt.Println("Original", original)
	fmt.Println("shallowCopy", shallowCopy)

	// modify shallow copy
	shallowCopy["apple"] = 10
	fmt.Println("\nafter modifying shallow copy its also changed original copy\n")
	fmt.Println("Original", original)
	fmt.Println("shallowCopy", shallowCopy)

	// deep copy which will not change original one
	// deep copy using loop
	deepCopy := make(map[string]int)
	for k, v := range original {
		deepCopy[k] = v
	}
	shallowCopy["banana"] = 10
	fmt.Println("\n After modifiying deepcopy:")
	fmt.Println("Original", original)
	fmt.Println("deepCopy", deepCopy)

}
