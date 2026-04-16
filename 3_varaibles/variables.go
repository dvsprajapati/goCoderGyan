package main

import "fmt"

func main() {

	var name string = "Divyesh"
	fmt.Println(name)

	var isAdult bool = false
	fmt.Println(isAdult)

	var Age int = 30
	fmt.Println(Age)

	// ShortHand Syntex (decalred variable and assigned value)
	sname := "Divyesh Prajapati"
	fmt.Println(sname)

	//infer
	var iname = "Hello Divyesh"
	fmt.Println(iname)

	// var price float32 = 14.55
	// var price = 25.5
	price := 14.55

	fmt.Println(price)

	// 👉 Go allows assigning multiple variables in a single statement.
	// a, b := 10, 20

	// Multiple assignment to existing variables
	// a, b = b, a  This swaps values without a temp variable.

	// Type inference with multiple assignment
	// a, b, c := 1, "go", true

	// Types inferred automatically:
	// a → int
	// b → string
	// c → bool

	// 	Interview one-liner 🧠

	// “Go supports multiple assignment where the right-hand side is evaluated first, making value swapping and multi-return handling safe and idiomatic.”

}
