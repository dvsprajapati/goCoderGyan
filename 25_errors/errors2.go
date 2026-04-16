package main

import (
	"errors"
	"fmt"
)

// Error Wrapping and Unwrapping
// Go 1.13 introduced error wrapping with %w verb:

func step1() error {
	return errors.New("database connection failed")
}

func step2() error {
	if err := step1(); err != nil {
		return fmt.Errorf("step2 failed: %w", err) // Wrap the error
	}
	return nil
}

func step3() error {
	if err := step2(); err != nil {
		return fmt.Errorf("step3 failed: %w", err) // Wrap again
	}
	return nil
}

func main() {
	err := step3()
	if err != nil {
		fmt.Println("Final error:", err)

		// Unwrap to get original error
		originalErr := errors.Unwrap(err)
		fmt.Println("Unwrapped once:", originalErr)

		// Check for specific error in chain
		if errors.Is(err, errors.New("database connection failed")) {
			fmt.Println("Found: database connection error in chain")
		}

		// Get all errors in chain
		fmt.Println("\nFull error chain:")
		for err != nil {
			fmt.Println("-", err)
			err = errors.Unwrap(err)
		}
	}
}
