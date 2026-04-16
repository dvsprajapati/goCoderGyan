// 3) Fan-In Pattern (Merge multiple channels into one)

package main

import (
	"fmt"
	"sync"
)

func merge(ch1, ch2 <-chan int) <-chan int {
	out := make(chan int)
	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()
		for v := range ch1 {
			out <- v
		}
	}()

	go func() {
		defer wg.Done()
		for v := range ch2 {
			out <- v
		}
	}()

	go func() {
		wg.Wait()
		close(out)
	}()

	return out
}

func main() {
	ch1 := make(chan int)
	ch2 := make(chan int)

	go func() {
		for i := 1; i <= 3; i++ {
			ch1 <- i
		}
		close(ch1)
	}()

	go func() {
		for i := 100; i <= 102; i++ {
			ch2 <- i
		}
		close(ch2)
	}()

	out := merge(ch1, ch2)
	for v := range out {
		fmt.Println(v)
	}
}

// ✅ Concepts: fan-in + waitgroup + closing channel safely
