package main

import (
	"fmt"
	"time"
)

// Yes, select in Go can only be used with channels.
// The select statement is specifically designed for channel operations and cannot be used with other types.
func main() {
	chan1 := make(chan int)
	chan2 := make(chan string)

	go func() {
		chan1 <- 10
	}()

	go func() {
		chan2 <- "Divyesh chhanel"
	}()

	time.Sleep(time.Second * 1)

	for i := 1; i <= 2; i++ {
		select {
		case chan1Val := <-chan1:
			fmt.Println("Received data from chan1", chan1Val)
		case chan2Val := <-chan2:
			fmt.Println("Received data from chan2", chan2Val)
		default:
			fmt.Println("Channel not found")
		}
	}
}
