package main

import (
	"fmt"
)

// 1. Built-in constraints
func Sum[T ~int | ~float64](numbers []T) T {
	var total T
	for _, n := range numbers {
		total += n
	}
	return total
}

// 2. Custom constraint using interface
type Number interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 |
		~float32 | ~float64
}

func Max[T Number](a, b T) T {
	if a > b {
		return a
	}
	return b
}

// 3. Constraint with methods
type Stringer interface {
	String() string
}

func PrintAll[T Stringer](items []T) {
	for _, item := range items {
		fmt.Println(item.String())
	}
}

type Person struct {
	Name string
	Age  int
}

func (p Person) String() string {
	return fmt.Sprintf("%s (%d)", p.Name, p.Age)
}

// 4. Constraint composition
type Comparable interface {
	Number | ~string
}

func Contains[T Comparable](slice []T, value T) bool {
	for _, v := range slice {
		if v == value {
			return true
		}
	}
	return false
}

// 5. Using 'comparable' built-in constraint
func FindIndex[T comparable](slice []T, value T) int {
	for i, v := range slice {
		if v == value {
			return i
		}
	}
	return -1
}

// 6. Constraint with type approximation (~)
type MyInt int

func Double[T ~int](x T) T {
	return x * 2
}

func main() {
	// Using Number constraint
	fmt.Println("Sum ints:", Sum([]int{1, 2, 3, 4, 5}))
	fmt.Println("Sum floats:", Sum([]float64{1.1, 2.2, 3.3}))

	// Max with custom type
	fmt.Println("Max:", Max(10, 20))
	fmt.Println("Max floats:", Max(3.14, 2.71))

	// Stringer constraint
	people := []Person{
		{"Alice", 30},
		{"Bob", 25},
		{"Charlie", 35},
	}
	PrintAll(people)

	// Comparable constraint
	fmt.Println("Contains 3?", Contains([]int{1, 2, 3, 4, 5}, 3))
	fmt.Println("Contains 'go'?", Contains([]string{"java", "go", "rust"}, "go"))

	// Comparable built-in
	fmt.Println("Index of 42:", FindIndex([]int{10, 20, 30, 42, 50}, 42))
	fmt.Println("Index of 'world':", FindIndex([]string{"hello", "world"}, "world"))

	// Type approximation
	var x MyInt = 10
	fmt.Println("Double MyInt:", Double(x))
}
