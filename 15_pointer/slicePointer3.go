package main

import "fmt"

func modify(s *[]int) {
	// Step 1: reslice
	*s = (*s)[:2] //[1,2]

	// Step 2: append (may overwrite)
	*s = append(*s, 100) //[1,2,100]

	// Step 3: modify
	(*s)[0] = 500  // [500,2,100]

	// Step 4: append again
	*s = append(*s, 200) //[500,2,100,200]

	fmt.Println("Inside modify:", *s)
}

func main() {
	a := make([]int, 3, 5)
	a[0], a[1], a[2] = 1, 2, 3

	b := a[:2] // reslice [1,2]
	c := a     // full slice [1,2,3]

	b = append(b, 10) // ⚠️ overwrite possible  [1,2,10]

	modify(&b)

	fmt.Println("Final a:", a) // [500,2,100]
	fmt.Println("Final b:", b) // [500,2,100,200]
	fmt.Println("Final c:", c) // [500,2,100]
}
