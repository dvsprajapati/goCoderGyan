package main

import "fmt"

// Example 2: Load Balancer / Fan-in Pattern

func fanInSelect(input1, input2 <-chan string) <-chan string {
	output := make(chan string)

	go func() {
		for {
			select {
			case msg := <-input1:
				output <- msg
			case msg := <-input2:
				output <- msg
			}
		}
	}()

	return output
}

func main() {
	ch1 := make(chan string)
	ch2 := make(chan string)

	merged := fanInSelect(ch1, ch2)

	go func() { ch1 <- "from ch1" }()
	go func() { ch2 <- "from ch2" }()

	for i := 0; i < 2; i++ {
		fmt.Println(<-merged)
	}
}
