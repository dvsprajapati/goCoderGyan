package main

import (
	"errors"
	"fmt"
	"os"
)

// 4. errors.Is() and errors.As()
// errors.Is() - Check for specific error

var (
	ErrUserNotFound = errors.New("user not found")
	ErrInvalidToken = errors.New("invalid token")
)

func findUser(id int) error {
	if id == 0 {
		// Wrap the sentinel error
		return fmt.Errorf("findUser: %w", ErrUserNotFound)
	}
	if id < 0 {
		return fmt.Errorf("findUser: %w", ErrInvalidToken)
	}
	return nil
}

func main() {
	// Using errors.Is()
	err := findUser(0)

	if errors.Is(err, ErrUserNotFound) {
		fmt.Println("Yes, it's a user not found error")
	}

	if errors.Is(err, ErrInvalidToken) {
		fmt.Println("Yes, it's an invalid token error")
	}

	// With standard library errors
	_, err = os.Open("non-existent-file.txt")
	if errors.Is(err, os.ErrNotExist) {
		fmt.Println("File doesn't exist")
	}

	// errors.Is works through wrapped errors
	wrappedErr := fmt.Errorf("context: %w", err)
	if errors.Is(wrappedErr, os.ErrNotExist) {
		fmt.Println("Still detects through wrapping")
	}
}
