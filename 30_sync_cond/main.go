package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	var mu sync.Mutex
	cond := sync.NewCond(&mu)

	queue := []int{}

	// Consumer
	go func() {
		mu.Lock()
		for len(queue) == 0 { // condition check MUST be in loop
			fmt.Println("Consumer waiting...")
			cond.Wait() // sleep until signal
		}

		fmt.Println("Consumer got:", queue[0])
		mu.Unlock()
	}()

	// Producer
	go func() {
		time.Sleep(2 * time.Second)

		mu.Lock()
		queue = append(queue, 10)
		fmt.Println("Producer added item")

		cond.Signal() // wake one waiting goroutine
		mu.Unlock()
	}()

	time.Sleep(3 * time.Second)
}
