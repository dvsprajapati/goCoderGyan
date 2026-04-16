package main

import (
	"errors"
	"fmt"
	"time"
)

// errors.As() - Type assertion for errors

// Custom error types
type NetworkError struct {
	URL     string
	Timeout time.Duration
}

func (e *NetworkError) Error() string {
	return fmt.Sprintf("network error: %s (timeout: %v)", e.URL, e.Timeout)
}

type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("validation error on %s: %s", e.Field, e.Message)
}

func fetchData(url string) error {
	// Simulate different errors
	if url == "" {
		return &ValidationError{Field: "url", Message: "cannot be empty"}
	}
	if url == "timeout.example.com" {
		return &NetworkError{URL: url, Timeout: 5 * time.Second}
	}
	return nil
}

func processRequest(url string) error {
	if err := fetchData(url); err != nil {
		// Wrap with context
		return fmt.Errorf("processRequest failed: %w", err)
	}
	return nil
}

func main() {
	urls := []string{"", "timeout.example.com", "valid.example.com"}

	for _, url := range urls {
		fmt.Printf("\nProcessing: %s\n", url)
		err := processRequest(url)

		if err != nil {
			// Check for specific error types
			var netErr *NetworkError
			if errors.As(err, &netErr) {
				fmt.Printf("Network error: %v\n", netErr)
				fmt.Printf("Details - URL: %s, Timeout: %v\n", netErr.URL, netErr.Timeout)
				continue
			}

			var valErr *ValidationError
			if errors.As(err, &valErr) {
				fmt.Printf("Validation error: %v\n", valErr)
				fmt.Printf("Details - Field: %s, Message: %s\n", valErr.Field, valErr.Message)
				continue
			}

			fmt.Printf("Unknown error: %v\n", err)
		} else {
			fmt.Println("Success!")
		}
	}
}
