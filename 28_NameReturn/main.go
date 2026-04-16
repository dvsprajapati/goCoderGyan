package main

import "fmt"

// ✅ Named return values
func calculate(x, y int) (sum int, product int, difference int) {
	// sum, product, and difference are already declared!
	sum = x + y // No need to declare - just assign
	product = x * y
	difference = x - y
	return // Naked return: returns named values
}

// ✅ Mixed named and unnamed
func split(name string) (first string, last string, length int) {
	// Logic here
	first = "John"
	last = "Doe"
	length = len(first + last)
	return // Naked return
}

// ❌ Regular (unnamed) return values
func regularCalculate(x, y int) (int, int, int) {
	sum := x + y
	product := x * y
	difference := x - y
	return sum, product, difference // Explicit return
}

func main() {
	s, p, d := calculate(10, 5)
	fmt.Printf("Sum: %d, Product: %d, Difference: %d\n", s, p, d)
}
