package main

import (
	"fmt"
	"time"
)

func main() {

	// no need to define "break" statment in go like other lang
	i := 2
	switch i {
	case 1:
		fmt.Println("One")
	case 2:
		fmt.Println("two")
	case 3:
		fmt.Println("Three")
	default:
		fmt.Println("Others")
	}

	// multiple condition statement
	switch time.Now().Weekday() {
	case time.Saturday, time.Sunday:
		fmt.Println("Weekend")
	default:
		fmt.Println("Working Day")
	}

	// type Switch
	whoAmI := func(i interface{}) {
		switch t := i.(type) { // can ignor t var like switch i.(type) {
		case int:
			fmt.Println("It's an integer", t)
		case string:
			fmt.Println("Its a string", t)
		case bool:
			fmt.Println("its boolean value", t)
		default:
			fmt.Println("Other type", t)
		}
	}

	whoAmI(55.29)

}
