package main

import (
	"errors"
	"fmt"
)

// https://www.youtube.com/watch?v=cPqKJ9KFPk8&t=162s
// Errors in Go are values - not exceptions.
// An error is just a simple Interface with just one method called Error and which return value as string.
// Here interface defined in the runtime so you don't have to import anything to use it

// 1. How to create an error? => two way we create a error

func main() {
	// Method 1 :  errors.New()
	// err1 := errors.New("Somthing went wrong")
	// fmt.Printf("Type: %T, Value: %v\n", err1, err1)

	// Method 2: fmt.Errorf() - with formatting
	// err2 := fmt.Errorf("user %d not found", 123)
	// fmt.Println("Error 2 ", err2)

	result, err := divide(10, 0)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Println("Result:", result)
}

func divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, errors.New("division by zero")

		//return 0, fmt.Errorf("Somthing %s", "Wrong")
	}
	return a / b, nil
}
