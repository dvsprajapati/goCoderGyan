package main

import "fmt"

// Variadic function - accepts variable number of arguments
func sum(numbers ...int) int {
	total := 0
	for _, num := range numbers {
		total += num
	}
	return total
}

// Mixing regular and variadic parameters
func printDetails(name string, scores ...int) {
	fmt.Printf("Name: %s\n", name)
	fmt.Printf("Scores: %v\n", scores)
	fmt.Printf("Total: %d\n", sum(scores...))
}

func main() {
	fmt.Println("Sum of 1, 2, 3:", sum(1, 2, 3))
	fmt.Println("Sum of 1 to 5:", sum(1, 2, 3, 4, 5))

	// Passing slice to variadic function
	numbers := []int{10, 20, 30}
	fmt.Println("Sum of slice:", sum(numbers...))

	printDetails("John", 85, 90, 78)
}
