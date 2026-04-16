package main

import "fmt"

func main() {
	// 1. Always check if key exists when zero value is valid
	counters := map[string]int{
		"a": 0,
		"b": 1,
	}

	// WRONG - can't distinguish between missing key and zero value
	fmt.Println("Value for 'a':", counters["a"])

	// RIGHT
	if value, exists := counters["a"]; exists {
		fmt.Println("Found 'a':", value)
	}

	if _, exists := counters["c"]; !exists {
		fmt.Println("'c' not found")
	}

	// 2. Maps are not safe for concurrent use
	// Use sync.RWMutex or sync.Map for concurrent access

	// 3. Memory consideration
	// Large maps can cause GC pauses

	// 4. Pre-allocating capacity
	// Good for performance when you know approximate size
	bigMap := make(map[int]string, 1000)
	_ = bigMap
}
