// Improved version of main1.go

package main

import (
	"fmt"
	"sync"
	"time"
)

var mu sync.Mutex
var condVar *sync.Cond
var data int
var ready bool // condition flag

func main() {
	condVar = sync.NewCond(&mu)

	go producer()
	go consumer()

	time.Sleep(6 * time.Second)
}

func producer() {
	for i := 1; i <= 5; i++ {
		time.Sleep(time.Second)

		mu.Lock()
		data = i
		ready = true
		fmt.Println("Produced:", data)

		condVar.Signal()
		mu.Unlock()
	}
}

func consumer() {
	for i := 1; i <= 5; i++ {
		mu.Lock()

		for !ready { // proper condition check
			condVar.Wait()
		}

		fmt.Println("Consumed:", data)
		ready = false // reset condition

		mu.Unlock()
	}
}
