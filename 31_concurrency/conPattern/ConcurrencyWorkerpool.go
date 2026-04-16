package main

import (
	"fmt"
	"sync"
)

func worker(id int, jobs <-chan int, results chan<- int, wg *sync.WaitGroup) {
	defer wg.Done()
	for job := range jobs {
		results <- job * job
		fmt.Println("Worker", id, "processed job", job)
	}
}

func main() {
	worker := 3
	totaljobs := 10
	jobs := make(chan int, totaljobs)
	results := make(chan int, totaljobs)

	var wg sync.WaitGroup

	// 3 workers
	for i := 1; i <= worker; i++ {
		wg.Add(1)
		go worker(i, jobs, results, &wg)
	}

	// Send jobs
	for j := 1; j <= totaljobs; j++ {
		jobs <- j
	}
	close(jobs)

	wg.Wait()
	close(results)

	for r := range results {
		fmt.Println("Result:", r)
	}
}

// ✅ Concepts: goroutine pool, channel fan-out, waitgroup
