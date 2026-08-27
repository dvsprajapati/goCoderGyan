package main

import "fmt"

func main() {
	// value type based data type has value based on data.
	var a int
	var b float64
	var c string
	var d bool

	fmt.Println(a) // 0
	fmt.Println(b) // 0.0
	fmt.Println(c) // ""
	fmt.Println(d) // false

	// for refernce type based data type has nil value
	var s []int
	var m map[string]int
	var p *int

	fmt.Println(s) // nil
	fmt.Println(m) // nil
	fmt.Println(p) // nil

	// empty
	st := ""
	fmt.Println(st)      // ""
	fmt.Println(len(st)) // 0

	arr := []int{}
	fmt.Println(arr)      // []
	fmt.Println(len(arr)) // 0

	mp := map[string]int{}
	fmt.Println(mp) // map[]

	type Person struct {
		Name string
		Age  int
	}

	pr := Person{}
	fmt.Println(pr) // { 0}
}

// var x Type → zero value (nil / default)
// x := Type{} → empty value (initialized)
