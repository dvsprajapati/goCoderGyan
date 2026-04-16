package main

import "fmt"

func main() {
	fmt.Println("=== Testing SLICE behavior ===")
	sliceTest()

	fmt.Println("\n=== Testing MAP behavior ===")
	mapTest()
}

func sliceTest() {
	s := []int{1, 2, 3}

	// Test 1: Modify element (works without pointer)
	modifyElement(s)
	fmt.Println("After modifyElement:", s) // [100 2 3]

	// Test 2: Append (doesn't work without pointer)
	tryToAppend(s)
	fmt.Println("After tryToAppend:", s) // Still [100 2 3]!

	// Test 3: Append with pointer (works)
	appendWithPointer(&s)
	fmt.Println("After appendWithPointer:", s) // [100 2 3 999]
}

func mapTest() {
	m := map[string]int{"a": 1, "b": 2}

	// ALL these work WITHOUT pointer!
	addToMap(m)
	fmt.Println("After addToMap:", m) // map[a:1 b:2 c:3]

	deleteFromMap(m)
	fmt.Println("After deleteFromMap:", m) // map[b:2 c:3]

	modifyMapElement(m)
	fmt.Println("After modifyMapElement:", m) // map[b:999 c:3]
}

// SLICE functions
func modifyElement(s []int) {
	if len(s) > 0 {
		s[0] = 100 // Works! Modifies shared array
	}
}

func tryToAppend(s []int) { // if we return then will get update value from where we call
	s = append(s, 999) // Doesn't affect caller!
}

func appendWithPointer(s *[]int) {
	*s = append(*s, 999) // Affects caller
}

// MAP functions (no pointers needed!)
func addToMap(m map[string]int) {
	m["c"] = 3 // Always affects caller
}

func deleteFromMap(m map[string]int) {
	delete(m, "a") // Always affects caller
}

func modifyMapElement(m map[string]int) {
	m["b"] = 999 // Always affects caller
}
