package main

import "fmt"

func modify(s []int) {
	s[1] = 200  // [1,200,3]
	s = append(s, 300) // [1,200,3,300]
	s[0] = 500         // [500,200,3,300]
	fmt.Println("Inside modify:", s)
}

func main() {
	a := make([]int, 2, 2)
	a[0], a[1] = 1, 2

	b := a
	b = append(b, 3)  // [1,2,3]

	modify(b)

	fmt.Println("Final a:", a) // [1,2]
	fmt.Println("Final b:", b) // [500,200,3]  
}