package main

import (
	"fmt"
)

// Define a custom constraint
type Addable interface {
	string | int | float64
}

// Generic function for addition/concatenation
func Add[T Addable](a, b T) T {
	return a + b // Works because + is defined for both string and int
}

// Generic function for multiple values
func Sum[T Addable](values ...T) T {
	var result T
	for _, v := range values {
		result += v
	}
	return result
}

func main() {
	// String concatenation
	str1, str2 := "Hello", "World"
	concat := Add(str1, str2)
	fmt.Println("String Add:", concat) // HelloWorld

	// Multiple string concatenation
	strings := Sum("Go", " ", "is", " ", "awesome!")
	fmt.Println("String Sum:", strings) // Go is awesome!

	// Integer sum
	int1, int2 := 10, 20
	sum := Add(int1, int2)
	fmt.Println("Integer Add:", sum) // 30

	// Multiple integer sum
	ints := Sum(1, 2, 3, 4, 5)
	fmt.Println("Integer Sum:", ints) // 15

	// Float sum
	floats := Sum(1.5, 2.5, 3.0)
	fmt.Println("Float Sum:", floats) // 7
}
