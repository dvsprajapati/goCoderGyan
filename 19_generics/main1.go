package main

import (
	"fmt"
)

// Generic function that works for strings and integers
func Process[T string | int](values []T) T {
	if len(values) == 0 {
		var zero T
		return zero
	}

	// Type switch to handle different operations
	switch v := any(values[0]).(type) {
	case string:
		var result string
		for _, val := range values {
			result += any(val).(string)
		}
		return any(result).(T)
	case int:
		var result int
		for _, val := range values {
			result += any(val).(int)
		}
		return any(result).(T)
	default:
		panic("unsupported type")
	}
}

func main() {
	// String concatenation
	strings := []string{"Hello", " ", "World", "!"}
	concatResult := Process(strings)
	fmt.Println("Concatenated:", concatResult) // Hello World!

	// Integer sum
	ints := []int{1, 2, 3, 4, 5}
	sumResult := Process(ints)
	fmt.Println("Sum:", sumResult) // 15
}
