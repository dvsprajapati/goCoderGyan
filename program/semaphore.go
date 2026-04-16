package main

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// Semaphore using buffered channel
type Semaphore chan struct{}

func NewSemaphore(n int) Semaphore {
	return make(chan struct{}, n)
}

func (s Semaphore) Release() {
	<-s
}

func main() {
	// Max 3 concurrent workers
	sem := NewSemaphore(3)

	var wg sync.WaitGroup

	for i := 1; i <= 10; i++ {
		wg.Add(1)
		go worker(i, sem, &wg)
	}

	wg.Wait()
	fmt.Println("All workers done")
}

func worker(id int, sem Semaphore, wg *sync.WaitGroup) {
	defer wg.Done()

	// Each worker waits max 2 seconds to acquire permit
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	fmt.Printf("Worker %d trying to acquire permit\n", id)

	select {
	case sem <- struct{}{}:
		// Acquired permit
		defer sem.Release()

		fmt.Printf("Worker %d started\n", id)
		time.Sleep(3 * time.Second) // simulate work
		fmt.Printf("Worker %d finished\n", id)

	case <-ctx.Done():
		fmt.Printf("Worker %d timed out waiting for permit\n", id)
		return
	}
}
