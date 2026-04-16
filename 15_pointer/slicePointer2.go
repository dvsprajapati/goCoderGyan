package main

import "fmt"

func modify(s []int) {
	s[1] = 200
	s = append(s, 300)
	s[0] = 500
	fmt.Println("Inside modify:", s)
}

func main() {
	a := make([]int, 2, 4)
	a[0] = 1
	a[1] = 2

	b := a
	b = append(b, 3)

	b[0] = 100

	modify(b)

	fmt.Println("Final a:", a)
	fmt.Println("Final b:", b)
}
