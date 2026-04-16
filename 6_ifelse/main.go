package main

import "fmt"

func main() {
	age := 18

	// if age >= 18 {
	// 	fmt.Println("Person is adult")
	// } else {
	// 	fmt.Println("Person is not adult")
	// }

	if age >= 18 {
		fmt.Println("Person is adult")
	} else if age >= 12 {
		fmt.Println("Person is teenger")
	} else {
		fmt.Println("Person is kid")
	}

	var role = "admin"
	var hasPermission = true

	// operator can used like ||, &&
	if role == "admin" || hasPermission {
		fmt.Println("Yes")
	}

	// we can declare a variable inside if construct
	if age := 15; age >= 18 {
		fmt.Println("Person is adult", age)
	} else if age >= 12 {
		fmt.Println("Person is teenger", age)
	}

	// go does not support ternary operator so we have to used if else condition.
}
