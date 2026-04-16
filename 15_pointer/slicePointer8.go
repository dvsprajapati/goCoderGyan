package main

import "fmt"

func modify(s *[]int) {
	*s = append(*s, 50)
	(*s)[0] = 99
}

func main() {
	a := make([]int, 2, 2)
	a[0], a[1] = 1, 2

	modify(&a)

	fmt.Println(a)
}
