package main

import "fmt"

func main() {

	fmt.Println("===Slice===")

	var s1 []int // nil slice (with nil slice append work only not work like this way "s1[0] = 10")
	s1 = append(s1, 10)
	fmt.Println(s1)

	s2 := []int{1, 2, 3} // with values
	fmt.Println(s2)

	s3 := make([]int, 5) // length = 5, all zero // empty slice means zero value [0,0,0,0,0]
	s3[0] = 10
	fmt.Println(s3)

	fmt.Println("===Map===")

	var m1 map[string]int // // nil map (cannot write)
	fmt.Println(m1)
	m1["divyesh"] = 30
	fmt.Println(m1) // It will ❌ panic: assignment to entry in nil map

	m2 := map[string]int{
		"age": 30,
	}
	fmt.Println(m2)

	m3 := make(map[string]int) // initialized with empty value
	fmt.Println(m3)
	m3["Rahul"] = 20
	fmt.Println(m3)

	fmt.Println("=====Pointer====")
	var po *int // nil pointer
	l := 10
	po = &l // assigned address
	fmt.Println(po)

	pn := new(int) // allocates memory, value = 0
	j := 15
	pn = &j
	fmt.Println(pn)

	// 1. Using var (Explicit Initialization)
	fmt.Println("===1. Using var (Explicit Initialization)==")

	var x int
	x = 10
	fmt.Println("Value of X", x)

	var y float32
	y = 3.14
	fmt.Println(y)

	var z bool
	z = true
	fmt.Println(z)

	var s string
	s = "Hello World dvs"
	fmt.Println(s)

	// 2. Type Inference with var
	fmt.Println("===2. Type Inference with var==")

	var name string = "Divyesh"
	fmt.Println(name)

	var isAdult bool = false
	fmt.Println(isAdult)

	var Age int = 30
	fmt.Println(Age)

	var price float32 = 150.75
	fmt.Println(price)

	// 3. Short Declaration (:=) — Inside Function Only
	fmt.Println("===Short Declaration (:=) — Inside Function Only==")
	a := 10
	fmt.Println(a)

	b := 3.14
	fmt.Println(b)

	c := true
	fmt.Println(c)

	d := "Hello world"
	fmt.Println(d)

	fmt.Println("===Initialize Multiple Variables==")
	l, m, n, j := 10, 25.4, true, "xyz"
	fmt.Println(l)
	fmt.Println(m)
	fmt.Println(n)
	fmt.Println(j)

}
