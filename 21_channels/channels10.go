package main

import (
	"fmt"
	"time"
)

// 6. Common Channel Patterns
// Pattern 1: Worker Pool

type Job struct {
	ID   int
	Work string
}

type Result struct {
	JobID    int
	Output   string
	WorkerID int
}

func worker(id int, jobs <-chan Job, results chan<- Result) {
	for job := range jobs {
		fmt.Printf("Worker %d processing job %d: %s\n",
			id, job.ID, job.Work)
		time.Sleep(time.Second) // Simulate work

		results <- Result{
			JobID:    job.ID,
			Output:   fmt.Sprintf("Processed: %s", job.Work),
			WorkerID: id,
		}
	}
	fmt.Printf("Worker %d finished\n", id)
}

func main() {
	// Create channels
	jobs := make(chan Job, 10)
	results := make(chan Result, 10)

	// Start worker pool (3 workers)
	for w := 1; w <= 3; w++ {
		go worker(w, jobs, results)
	}

	// Send jobs
	for j := 1; j <= 5; j++ {
		jobs <- Job{
			ID:   j,
			Work: fmt.Sprintf("Task %d", j),
		}
	}
	close(jobs) // Important: close to signal no more jobs

	// Collect results
	for r := 1; r <= 5; r++ {
		result := <-results
		fmt.Printf("Result: Job %d -> Worker %d: %s\n",
			result.JobID, result.WorkerID, result.Output)
	}

	// Alternative: range over results (need to close results channel)
	// go func() {
	//     for result := range results {
	//         fmt.Printf("Result: %+v\n", result)
	//     }
	// }()
}
