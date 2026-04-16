package main

import "fmt"

func modify(s []int) {
	s[1] = 200         // [1,200,3]
	s = append(s, 300) // new array created because capacity excced after append so [1,200,3,300]
	s[0] = 500         // [500,200,3,300]
}

func main() {
	a := make([]int, 2, 3)
	a[0], a[1] = 1, 2 // [1,2]

	b := a
	b = append(b, 3) // [1,2,3]

	modify(b)

	fmt.Println(a, b)
	// a => [1,200]
	// b => [1,200,3]
}
