/* Simple rate limitor*/
package main

import (
	"fmt"
	"time"
)

func rateLimiter(requests <-chan int, limiter <-chan time.Time) {
	for req := range requests {
		<-limiter // wait for permission
		fmt.Println("processed request:", req, "at", time.Now().Format("15:04:05"))
	}
}

func main() {
	requests := make(chan int, 5)
	// send requests
	for i := 1; i <= 5; i++ {
		requests <- i
	}
	close(requests)
	// allows 1 request per second
	limiter := time.Tick(1 * time.Second)
	rateLimiter(requests, limiter)
}
