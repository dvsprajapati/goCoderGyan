package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	pingpongCh := make(chan string)
	wg := sync.WaitGroup{}
	wg.Add(2)
	// ping go routine
	go ping(&wg, pingpongCh)

	// pong go routine
	go pong(&wg, pingpongCh)

	wg.Wait()

}

func ping(wg *sync.WaitGroup, pingpongCh chan string) {
	defer wg.Done()
	for i := 1; i <= 5; i++ {
		pingpongCh <- "ping"
		fmt.Println("ping", i)
		time.Sleep(time.Millisecond * 300)
		<-pingpongCh
	}
}

func pong(wg *sync.WaitGroup, pingpongCh chan string) {
	defer wg.Done()
	for i := 1; i <= 5; i++ {
		<-pingpongCh
		fmt.Println("pong", i)
		time.Sleep(time.Millisecond * 300)
		pingpongCh <- "pong"
	}
}
