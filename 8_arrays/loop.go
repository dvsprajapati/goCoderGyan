package main

import "fmt"

func main() {

	var num = [6]int{1, 2, 3, 4, 5, 6}
	fmt.Println(num)

	// 1. Basic for loop with index (standared for loop)
	for i := 0; i < len(num); i++ {
		fmt.Printf("Index: %d and Value: %d \n", i, num[i])
	}

	// 2. Range loop index
	fruits := [3]string{"mango", "banana", "cherry"}
	for index, value := range fruits {
		fmt.Printf("Index: %d and Value: %s \n", index, value)
	}

	// Skip index with _
	for _, value := range fruits {
		fmt.Printf("Value: %s \n", value)
	}

	//  Iterating with break/continue

	for _, num := range num {
		if num%2 == 0 {
			continue // Skip even numbers
		}
		if num > 5 {
			break // Stop iteration
		}
		fmt.Println(num)
	}
}
