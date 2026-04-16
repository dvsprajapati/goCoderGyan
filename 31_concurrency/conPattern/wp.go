// 1) Production Worker Pool + Context Cancel + Error Handling (Best Senior Question)
// ✅ Features

// ✅ fixed workers
// ✅ job channel + result channel
// ✅ context cancel (stop all workers)
// ✅ error handling
// ✅ graceful close

package main

import (
	"context"
	"fmt"
	"sync"
	"time"
)

type Job struct {
	ID    int
	Value int
}

type Result struct {
	JobID int
	Out   int
	Err   error
}

func worker(ctx context.Context, id int, jobs <-chan Job, results chan<- Result, wg *sync.WaitGroup) {
	defer wg.Done()

	for {
		select {
		case <-ctx.Done():
			fmt.Println("Worker", id, "stopping:", ctx.Err())
			return

		case job, ok := <-jobs:
			if !ok {
				return
			}

			// simulate processing
			time.Sleep(200 * time.Millisecond)

			// Example error condition
			if job.Value < 0 {
				results <- Result{JobID: job.ID, Err: fmt.Errorf("invalid value %d", job.Value)}
				continue
			}

			results <- Result{JobID: job.ID, Out: job.Value * job.Value}
		}
	}
}

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	jobs := make(chan Job)
	results := make(chan Result)

	var wg sync.WaitGroup

	// Start workers
	workerCount := 3
	for i := 1; i <= workerCount; i++ {
		wg.Add(1)
		go worker(ctx, i, jobs, results, &wg)
	}

	// Close results after all workers exit
	go func() {
		wg.Wait()
		close(results)
	}()

	// Produce jobs
	go func() {
		for i := 1; i <= 8; i++ {
			val := i
			if i == 5 {
				val = -5 // will produce error
			}
			jobs <- Job{ID: i, Value: val}
		}
		close(jobs)
	}()

	// Consume results
	for r := range results {
		if r.Err != nil {
			fmt.Println("Result error:", r.Err)
			cancel() // stop all workers on first error (senior design choice)
			break
		}
		fmt.Println("Result:", r.JobID, "=>", r.Out)
	}
}
