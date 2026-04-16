package main

import (
	"context"
	"fmt"
	"sync"
	"time"
)

func worker(ctx context.Context, id int, jobs <-chan int, results chan<- int, wg *sync.WaitGroup) {
	defer wg.Done()

	for {
		select {
		case job, ok := <-jobs:
			if !ok {
				fmt.Printf("Worker %d exiting\n", id)
				return
			}

			fmt.Printf("Worker %d processing job %d\n", id, job)
			time.Sleep(time.Second) // simulate work

			results <- job * 2

		case <-ctx.Done():
			fmt.Printf("Worker %d cancelled\n", id)
			return
		}
	}
}

func main() {
	totalWorkers := 3
	totalJobs := 10

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	jobs := make(chan int,totalJobs)
	results := make(chan int,totalJobs)

	var wg sync.WaitGroup

	// Start workers
	for i := 1; i <= totalWorkers; i++ {
		wg.Add(1)
		go worker(ctx, i, jobs, results, &wg)
	}

	// Send jobs
	go func() {
		for j := 1; j <= totalJobs; j++ {
			jobs <- j
		}
		close(jobs)
	}()

	// Cancel after 3 seconds (demo)
	go func() {
		time.Sleep(3 * time.Second)
		fmt.Println("Cancelling...")
		cancel()
	}()

	// Close results after all workers finish
	go func() {
		wg.Wait()
		close(results)
	}()

	// Read results
	for r := range results {
		fmt.Printf("Result: %d\n", r)
	}
}

// package main

// import (
// 	"context"
// 	"fmt"
// 	"sync"
// 	"time"
// )

// func worker(ctx context.Context, id int, jobsChan <-chan int, resultChan chan<- Result, wg *sync.WaitGroup) {
// 	defer wg.Done()
// 	for job := range jobsChan {
// 		// Quick context check
// 		select {
// 		case <-ctx.Done():
// 			fmt.Printf("Worker %d cancelled\n", id)
// 			return
// 		default:
// 			// Continue
// 		}

// 		fmt.Printf("Worker %d started job %d\n", id, job)
// 		time.Sleep(time.Second)
// 		fmt.Printf("Worker %d finished job %d\n", id, job)

// 		resultChan <- Result{
// 			WorkerId: id,
// 			JobID:    job,
// 			Output:   job * 2,
// 		}
// 	}
// 	fmt.Printf("Worker %d shutting down\n", id)
// }

// type Result struct {
// 	WorkerId int
// 	JobID    int
// 	Output   int
// }

// func main() {
// 	totalWorkers := 3
// 	totalJobs := 20

// 	// Add context with cancellation
// 	ctx, cancel := context.WithCancel(context.Background())
// 	defer cancel()

// 	jobsChan := make(chan int, totalJobs)
// 	resultChan := make(chan Result, totalJobs)

// 	var wg sync.WaitGroup
// 	for i := 1; i <= totalWorkers; i++ {
// 		wg.Add(1)
// 		go worker(ctx, i, jobsChan, resultChan, &wg)
// 	}

// 	// Send all jobs
// 	for j := 1; j <= totalJobs; j++ {
// 		jobsChan <- j
// 	}
// 	close(jobsChan)

// 	// Optional: Cancel after 2 seconds (for testing)
// 	go func() {
// 		time.Sleep(2 * time.Second)
// 		fmt.Println("Cancelling after 2 seconds...")
// 		cancel()
// 	}()

// 	// Wait and close
// 	go func() {
// 		wg.Wait()
// 		close(resultChan)
// 	}()

// 	// Collect results
// 	for result := range resultChan {
// 		fmt.Printf("Job %d processed by Worker %d -- Result = %d\n",
// 			result.JobID,
// 			result.WorkerId,
// 			result.Output,
// 		)
// 	}
// }
