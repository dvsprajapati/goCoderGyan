package main

import "fmt"

// 1. Basic generic function
func PrintSlice[T any](s []T) {
	for _, v := range s {
		fmt.Print(v, " ")
	}
	fmt.Println()
}

// 2. Generic function with multiple type parameters
func Pair[T1, T2 any](first T1, second T2) (T1, T2) {
	return first, second
}

// 3. Generic struct
type Container[T any] struct {
	value T
}

func (c *Container[T]) Set(value T) {
	c.value = value
}

func (c Container[T]) Get() T {
	return c.value
}

// 4. Generic method
func (c Container[T]) Transform(fn func(T) T) Container[T] {
	return Container[T]{value: fn(c.value)}
}

func main() {
	// Using generic function
	intSlice := []int{1, 2, 3, 4, 5}
	stringSlice := []string{"hello", "world", "golang"}

	PrintSlice(intSlice)    // Works with []int
	PrintSlice(stringSlice) // Works with []string

	// Using multiple type parameters
	a, b := Pair(30, "hello")
	fmt.Printf("Pair: %v, %v\n", a, b)

	// Using generic struct
	intContainer := Container[int]{value: 100}
	fmt.Println("Int container:", intContainer.Get())

	stringContainer := Container[string]{value: "golang"}
	fmt.Println("String container:", stringContainer.Get())

	// Transform method
	newContainer := intContainer.Transform(func(x int) int {
		return x * 2
	})
	fmt.Println("Transformed:", newContainer.Get())
}
