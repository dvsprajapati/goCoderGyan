package main

import "fmt"

func modify(s *[]int) {
	(*s)[1] = 200 //[1,200]
	*s = append(*s, 300)  // //[1,200,300]
	(*s)[0] = 500  // [500,200,300]
	fmt.Println("Inside modify:", *s)
}

func main() {
	a := make([]int, 2, 4)
	a[0], a[1] = 1, 2

	b := a

	modify(&b)

	fmt.Println("Final a:", a) // [500,200]
	fmt.Println("Final b:", b) // [500,200,300] 
}
