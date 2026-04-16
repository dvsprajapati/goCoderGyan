package main

import "fmt"

func main() {
	result := factorial(5)
	fmt.Println("Result:", result)
}

func factorial(n int) int {
	result := 1
	for i := 2; i <= n; i++ {
		result = result * i
	}
	return result
}


