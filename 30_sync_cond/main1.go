package main

import (
	"sync"
	"time"
)

var mu sync.Mutex
var data int
var condVar *sync.Cond

func main() {
	condVar = sync.NewCond(&mu)

	go producer()
	go consumer()

	time.Sleep(time.Second * 5)
}

func producer() {
	for i := 1; i <= 5; i++ {
		mu.Lock()
		data = i
		condVar.Signal()
		//condVar.Broadcast()
		mu.Unlock()
		time.Sleep(time.Second)
	}
}

func consumer() {
	for i := 1; i <= 5; i++ {
		counter := 0
		mu.Lock()
		for data != i {
			counter++
			condVar.Wait()
		}
		println(data, counter)
		mu.Unlock()
	}
}
