package main

import (
	"fmt"
	"time"
)

// 7. Advanced Channel Techniques
// Channel of Channels

func worker(id int, jobs <-chan int, results chan<- int) {
	for job := range jobs {
		fmt.Printf("Worker %d processing job %d\n", id, job)
		time.Sleep(time.Second)
		results <- job * 2
	}
}

func orchestrator(numJobs, numWorkers int) {
	jobs := make(chan int, numJobs)
	results := make(chan int, numJobs)

	// Start workers
	for i := 1; i <= numWorkers; i++ {
		go worker(i, jobs, results)
	}

	// Send jobs
	for j := 1; j <= numJobs; j++ {
		jobs <- j
	}
	close(jobs)

	// Collect results
	for r := 1; r <= numJobs; r++ {
		fmt.Printf("Result: %d\n", <-results)
	}
}

func main() {
	// Channel of channels pattern
	fmt.Println("Channel of channels example:")

	// Create a channel that sends channels
	chOfChs := make(chan chan int)

	// Producer that creates channels
	go func() {
		for i := 0; i < 3; i++ {
			ch := make(chan int)
			chOfChs <- ch // Send the channel

			// Send data through the channel
			go func(ch chan int, value int) {
				ch <- value * 10
				close(ch)
			}(ch, i+1)
		}
		close(chOfChs)
	}()

	// Consumer that receives from channels
	for ch := range chOfChs {
		for value := range ch {
			fmt.Printf("Received: %d\n", value)
		}
	}

	// Real-world use case: Dynamic worker pools
	fmt.Println("\nOrchestrator pattern:")
	orchestrator(5, 2)
}
