package main

import "fmt"

func modify(s []int) {
	s[0] = 50                        // [50,2,3]
	s = append(s, 60)                // [50,2,3,60]
	s[2] = 70                        // [50,2,70,60]
	fmt.Println("Inside modify:", s) //[50,2,70,60]
}

func main() {
	a := make([]int, 2, 3)
	a[0], a[1] = 1, 2

	b := a
	b = append(b, 3) // [1,2,3]

	modify(b)

	fmt.Println("Final a:", a) //[50,2]
	fmt.Println("Final b:", b) //[50,2,3]
}
