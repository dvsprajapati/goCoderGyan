package main

import "fmt"

// Function returning multiple values
func divideAndRemainder(a, b int) (int, int) {
	quotient := a / b
	remainder := a % b
	return quotient, remainder
}

// Named return values
func calculateStats(numbers []int) (sum, average float64) {
	total := 0
	for _, num := range numbers {
		total += num
	}
	sum = float64(total)
	average = sum / float64(len(numbers))
	return // Naked return - returns the named values
}

func main() {
	q, r := divideAndRemainder(10, 3)
	fmt.Printf("Quotient: %d, Remainder: %d\n", q, r)

	s, avg := calculateStats([]int{1, 2, 3, 4, 5})
	fmt.Printf("Sum: %.2f, Average: %.2f\n", s, avg)
}
