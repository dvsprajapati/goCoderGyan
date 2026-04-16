package main

import "fmt"

// Higher-Order Functions means Function that takes another function as parameter

func main() {
	numbers := []int{1, 2, 3, 4, 5, 6}

	// doubled each number
	doubled := apply(numbers, func(x int) int {
		return x * 2
	})

	square := apply(numbers, func(x int) int {
		return x * x
	})

	fmt.Println("doubled::", doubled)
	fmt.Println("square::", square)

	// Using multiplier
	double := multiplier(2)
	triple := multiplier(3)

	fmt.Println("Double of 5:", double(5))
	fmt.Println("Triple of 5:", triple(5))

}

// Function that takes another function as parameter
func apply(numbers []int, operations func(int) int) []int {
	result := make([]int, len(numbers))
	for i, v := range numbers {
		result[i] = operations(v)
	}
	return result
}

// Function that returns another function
func multiplier(factor int) func(int) int {
	return func(x int) int {
		return x * factor
	}
}
