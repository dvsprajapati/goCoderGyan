package main

import (
	"fmt"
	"time"
)

// Example 1: Worker Pool with Graceful Shutdown

func workerPoolSelect(id int, jobs <-chan int, results chan<- int, done <-chan struct{}) {
	for {
		select {
		case job := <-jobs:
			// Process job
			time.Sleep(time.Second)
			results <- job * 2
			fmt.Printf("Worker %d processed job %d\n", id, job)

		case <-done: // ⭐ Graceful shutdown signal
			fmt.Printf("Worker %d shutting down\n", id)
			return
		}
	}
}

func main() {
	jobs := make(chan int, 10)
	results := make(chan int, 10)
	done := make(chan struct{})

	// Start workers
	for i := 1; i <= 3; i++ {
		go workerPoolSelect(i, jobs, results, done)
	}

	// Send jobs
	for j := 1; j <= 5; j++ {
		jobs <- j
	}

	// Shutdown after 3 seconds
	time.Sleep(3 * time.Second)
	close(done) // Signal all workers to stop
	time.Sleep(1 * time.Second)
}
