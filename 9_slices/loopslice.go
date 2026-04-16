package main

import (
	"fmt"
)

func main() {

	var num = []int{1, 2, 3, 4, 5, 6}
	fmt.Println(num)

	// 1. Basic for loop with index (standared for loop)
	for i := 0; i < len(num); i++ {
		fmt.Printf("Index: %d and Value: %d \n", i, num[i])
	}

	// 2. Range loop index
	fruits := []string{"mango", "banana", "cherry"}
	for index, value := range fruits {
		fmt.Printf("Index: %d and Value: %s \n", index, value)
	}

	// Skip index with _
	for _, value := range fruits {
		fmt.Printf("Value: %s \n", value)
	}

	var nums = [][]int{{1, 2, 3}, {4, 5, 6}, {7, 8, 9}}
	fmt.Println(nums)
	for _, value := range nums {
		fmt.Println(value)
		for _, intval := range value {
			fmt.Println(intval)
		}
	}
}
