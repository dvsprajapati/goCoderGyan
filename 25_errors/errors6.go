package main

import (
	"errors"
	"fmt"
)

// 5. Error Design Patterns
// Pattern 1: Sentinel Errors

// Define sentinel errors at package level
var (
	ErrNotFound     = errors.New("not found")
	ErrUnauthorized = errors.New("unauthorized")
	ErrInvalidInput = errors.New("invalid input")
)

func getUser(id int) (string, error) {
	if id == 0 {
		return "", ErrNotFound
	}
	if id < 0 {
		return "", ErrInvalidInput
	}
	return fmt.Sprintf("user-%d", id), nil
}

func main() {
	user, err := getUser(0)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			fmt.Println("Handle not found...")
		}
	}
	fmt.Println("User:", user)
}
