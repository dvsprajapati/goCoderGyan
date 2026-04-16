package main

import "fmt"

// Unbuffered Channels (Synchronous)
// func main() {
// 	ch := make(chan string) // Unbuffered

// 	go func() {
// 		ch <- "Hello Divyesh" // Blocks until receiver is ready
// 	}()

// 	msg := <-ch      // Blocks until sender is ready
// 	fmt.Println(msg) // Hello

// 	close(ch) // Close channel when done
// }

// Buffered Channels (Asynchronous)
func main() {
	ch := make(chan int, 3) // Buffered with capacity 3

	ch <- 1 // Doesn't block (buffer has space)
	ch <- 2
	ch <- 3

	// ch <- 4 // Would block (buffer full)

	fmt.Println(<-ch) // 1
	fmt.Println(<-ch) // 2
	fmt.Println(<-ch) // 3
}
