package main

import "fmt"

// in go lang for looping only "for" keyword available.
// "while", " do while" not available.

// for => only construct in go for looping.
func main() {

	// while loop using for
	// i := 1
	// for i <= 3 {
	// 	fmt.Println(i)
	// 	i++
	// }

	// infinite loop
	// for {
	// 	println("dvs")
	// }

	// classic for loop
	// for i := 0; i <= 3; i++ {
	// 	// if i == 2 {
	// 	// 	break
	// 	// }
	// 	// if i == 1 {
	// 	// 	continue
	// 	// }
	// 	println(i)
	// }

	// not able to start with custom start like i:=1
	for i := range 3 { // output 0,1,2
		fmt.Println(i)
	}

	// If you want to start from 1 instead of 0:
	// Method 1: Traditional loop
	for i := 1; i <= 3; i++ {
		fmt.Println(i) // Output: 1, 2, 3
	}

	// Method 2: Range with offset
	for i := range make([]int, 3) {
		fmt.Println(i + 1) // Output: 1, 2, 3
	}

	// Method 3: Pre-initialized slice
	numbers := []int{1, 2, 3}
	for i, v := range numbers {
		fmt.Println(i, v) // Output: 0 1, 1 2, 2 3
	}
}
