package main

import (
	"errors"
	"fmt"
	"os"
)

// Method 3: Implementing error interface

type ValidationError struct {
	Field   string
	Message string
}

// Implement error interface
func (e *ValidationError) Error() string {
	return fmt.Sprintf("validation error on %s: %s", e.Field, e.Message)
}

func main() {
	// Always expose errors as `error` interface
	var err error = &ValidationError{
		Field:   "email",
		Message: "invalid format",
	}

	fmt.Println("Error:", err)

	// Method 4: Using os/io package errors
	err4 := os.ErrNotExist
	fmt.Println("Error 4:", err4)

	// Method 5: Sentinel errors (predefined errors)
	var ErrInvalidInput = errors.New("invalid input")
	fmt.Println("Error 5:", ErrInvalidInput)
}
