package main

import "fmt"

func main() {
	arr := []int{1, 56, 98, 23, 467, 0, 1, 0, 1, 0, 1, 54}

	// take 2 buffered or unbuffered channel does not matter
	evenCh := make(chan int)
	oddCh := make(chan int)

	// Goroutine 1: send evens
	go func() {
		for _, v := range arr {
			if v%2 == 0 {
				evenCh <- v
			}
		}
		close(evenCh)
	}()

	// Goroutine 2: send odds
	go func() {
		for _, v := range arr {
			if v%2 != 0 {
				oddCh <- v
			}
		}
		close(oddCh)
	}()

	// Print in same sequence as input
	for _, v := range arr {
		if v%2 == 0 {
			fmt.Println("Even:", <-evenCh)
		} else {
			fmt.Println("Odd:", <-oddCh)
		}
	}
}
