package main

import "fmt"

func main() {
	// Scenario 1: Enough capacity - modifies original
	s1 := make([]int, 3) // [0, 0], cap=3
	s1[0], s1[1] = 1, 2
	modified(s1)
	fmt.Println("s1:", s1)

}

func modified(s []int) {
	s[2] = 4
}
