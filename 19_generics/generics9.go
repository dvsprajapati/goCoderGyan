package main

import (
	"fmt"
	"time"
)

//  Performance Considerations

// 1. Generic vs Interface performance
func GenericSum[T ~int](numbers []T) T {
	var total T
	for _, n := range numbers {
		total += n
	}
	return total
}

func InterfaceSum(numbers []interface{}) interface{} {
	var total int
	for _, n := range numbers {
		total += n.(int)
	}
	return total
}

// 2. Type assertion overhead
func ProcessGeneric[T any](value T) {
	// No type assertion needed at runtime
	_ = value
}

func ProcessInterface(value interface{}) {
	// Type assertion happens at runtime
	_ = value.(int)
}

// 3. Memory allocation
func ReturnGeneric[T any](value T) T {
	return value // No allocation
}

func ReturnInterface(value interface{}) interface{} {
	return value // May allocate if value is not pointer
}

func main() {
	// Performance comparison
	const size = 1000000

	// Generic approach
	intSlice := make([]int, size)
	for i := 0; i < size; i++ {
		intSlice[i] = i
	}

	start := time.Now()
	_ = GenericSum(intSlice)
	genericTime := time.Since(start)

	// Interface approach
	interfaceSlice := make([]interface{}, size)
	for i := 0; i < size; i++ {
		interfaceSlice[i] = i
	}

	start = time.Now()
	_ = InterfaceSum(interfaceSlice)
	interfaceTime := time.Since(start)

	fmt.Printf("Generic sum time: %v\n", genericTime)
	fmt.Printf("Interface sum time: %v\n", interfaceTime)
	fmt.Printf("Generic is %.2fx faster\n",
		float64(interfaceTime.Nanoseconds())/float64(genericTime.Nanoseconds()))

	// Benchmark type assertions
	iterations := 10000000
	var result int

	start = time.Now()
	for i := 0; i < iterations; i++ {
		result += ProcessGeneric(i)
	}
	genericCallTime := time.Since(start)

	start = time.Now()
	for i := 0; i < iterations; i++ {
		result += ProcessInterface(i).(int)
	}
	interfaceCallTime := time.Since(start)

	fmt.Printf("\nGeneric call time: %v\n", genericCallTime)
	fmt.Printf("Interface call time: %v\n", interfaceCallTime)
	fmt.Printf("Ratio: %.2fx\n",
		float64(interfaceCallTime.Nanoseconds())/float64(genericCallTime.Nanoseconds()))

	_ = result // Use result to avoid compiler optimization removal
}
