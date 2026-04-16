package main

import "fmt"

// Best Practices and Limitations

// Best Practice 1: Keep constraints simple
type Addable interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 |
		~float32 | ~float64 | ~string
}

func Add[T Addable](a, b T) T {
	return a + b
}

// Best Practice 2: Use type inference when possible
func Process[T any](value T) {
	fmt.Printf("Processing %v of type %T\n", value, value)
}

// Best Practice 3: Avoid over-genericizing
// Good: Specific, clear purpose
func Find[T comparable](slice []T, value T) int {
	for i, v := range slice {
		if v == value {
			return i
		}
	}
	return -1
}

// Bad: Too generic, unclear purpose
func DoSomething[T, U, V any](a T, b U, c V) (T, U, V) {
	return a, b, c
}

// Limitation 1: No generic methods (only generic types)
type Processor struct{}

// This doesn't work:
// func (p Processor) Process[T any](value T) { }

// Workaround: Make the type generic
type GenericProcessor[T any] struct{}

func (gp GenericProcessor[T]) Process(value T) {
	fmt.Println("Processing:", value)
}

// Limitation 2: No generic interface methods
type Writer interface {
	// This doesn't work:
	// Write[T any](data T) error

	Write(data interface{}) error
}

// Limitation 3: No variadic type parameters
// func Concat[T any](items ...T) []T { } // Doesn't work as expected

// Workaround for variadic generics
func Concat[T any](slices ...[]T) []T {
	var totalLen int
	for _, slice := range slices {
		totalLen += len(slice)
	}

	result := make([]T, totalLen)
	var i int
	for _, slice := range slices {
		i += copy(result[i:], slice)
	}
	return result
}

func main() {
	// Type inference
	Process(42)      // T inferred as int
	Process("hello") // T inferred as string
	Process(3.14)    // T inferred as float64

	// Generic type inference in function calls
	a := Add(10, 20)           // T inferred as int
	b := Add(3.14, 2.71)       // T inferred as float64
	c := Add("Hello, ", "Go!") // T inferred as string

	fmt.Println("Add ints:", a)
	fmt.Println("Add floats:", b)
	fmt.Println("Add strings:", c)

	// Generic processor
	intProcessor := GenericProcessor[int]{}
	intProcessor.Process(100)

	stringProcessor := GenericProcessor[string]{}
	stringProcessor.Process("test")

	// Concatenation workaround
	slice1 := []int{1, 2, 3}
	slice2 := []int{4, 5, 6}
	slice3 := []int{7, 8, 9}

	concatenated := Concat(slice1, slice2, slice3)
	fmt.Println("Concatenated:", concatenated)

	// Find function
	names := []string{"Alice", "Bob", "Charlie"}
	index := Find(names, "Bob")
	fmt.Printf("Found 'Bob' at index: %d\n", index)
}
