package main

import (
	"errors"
	"fmt"
)

// Pattern 2: Opaque Errors

type temporary interface {
	Temporary() bool
}

// Internal error type
type networkError struct {
	message string
	temp    bool
}

func (e *networkError) Error() string {
	return e.message
}

func (e *networkError) Temporary() bool {
	return e.temp
}

// Public API returns only error interface
func fetchData() error {
	return &networkError{
		message: "connection timeout",
		temp:    true,
	}
}

func main() {
	err := fetchData()

	// Check behavior without knowing concrete type
	var tempErr temporary
	if errors.As(err, &tempErr) && tempErr.Temporary() {
		fmt.Println("Temporary error, will retry...")
	} else {
		fmt.Println("Permanent error:", err)
	}
}
