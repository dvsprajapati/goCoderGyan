package main

import (
	"fmt"
	"strings"
)

// Pattern 3: Pipeline

func main() {
	// Stage 1: Generate data
	generator := func(done <-chan interface{}, values ...string) <-chan string {
		ch := make(chan string)
		go func() {
			defer close(ch)
			for _, v := range values {
				select {
				case <-done:
					return
				case ch <- v:
				}
			}
		}()
		return ch
	}

	// Stage 2: Transform data (to uppercase)
	toUpper := func(done <-chan interface{}, in <-chan string) <-chan string {
		out := make(chan string)
		go func() {
			defer close(out)
			for s := range in {
				select {
				case <-done:
					return
				case out <- strings.ToUpper(s):
				}
			}
		}()
		return out
	}

	// Stage 3: Add prefix
	addPrefix := func(done <-chan interface{}, prefix string, in <-chan string) <-chan string {
		out := make(chan string)
		go func() {
			defer close(out)
			for s := range in {
				select {
				case <-done:
					return
				case out <- prefix + s:
				}
			}
		}()
		return out
	}

	// Stage 4: Consumer
	done := make(chan interface{})
	defer close(done)

	// Build pipeline
	values := generator(done, "apple", "banana", "cherry", "date")
	upperValues := toUpper(done, values)
	prefixedValues := addPrefix(done, "FRUIT: ", upperValues)

	// Consume pipeline output
	for v := range prefixedValues {
		fmt.Println(v)
	}

	/* Output:
	   FRUIT: APPLE
	   FRUIT: BANANA
	   FRUIT: CHERRY
	   FRUIT: DATE
	*/
}
