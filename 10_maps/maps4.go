package main

import "fmt"

func main() {
	// 1. Counting frequencies
	words := []string{"apple", "banana", "apple", "orange", "banana", "apple"}
	frequency := make(map[string]int)

	for _, word := range words {
		frequency[word]++
	}
	fmt.Println("Word frequencies:", frequency)

	// 2. Set implementation using map
	set := make(map[string]bool)
	items := []string{"a", "b", "c", "a", "b"}

	for _, item := range items {
		set[item] = true
	}
	fmt.Println("Unique items:", len(set))

	// 3. Inverted map (swap keys and values)
	original := map[string]int{"a": 1, "b": 2, "c": 3}
	inverted := make(map[int]string)

	for key, value := range original {
		inverted[value] = key
	}
	fmt.Println("Inverted map:", inverted)

	// using shorthand declartion to add/update
	d := 2
	original["d"] = d
	fmt.Println("original map:", original)

	// conditional update (increment if exists, otherwise set to 1)
	if value, exists := original["a"]; exists {
		original["a"] = value + 1
	} else {
		original["a"] = 1
	}
	fmt.Println("after conditional update original map:", original)

	

	// 4. Default values
	config := map[string]string{
		"host": "localhost",
		"port": "8080",
	}

	// Get with default
	timeout := config["timeout"]
	if timeout == "" {
		timeout = "30s" // Default value
	}
	fmt.Println("Timeout:", timeout)
}
