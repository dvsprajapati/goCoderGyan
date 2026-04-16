package main

import (
	"fmt"
	"sync"
	"time"
)

func worker(id int, jobsChan <-chan int, resultChan chan<- Result, wg *sync.WaitGroup) {
	defer wg.Done()
	for job := range jobsChan {
		fmt.Printf("Worker %d started job %d\n", id, job)
		time.Sleep(time.Second)
		fmt.Printf("Worker %d finished %d job\n", id, job)

		resultChan <- Result{
			WorkerId: id,
			JobID:    job,
			Output:   job * 2,
		}
	}
	fmt.Println("Working shutting down")
}

type Result struct {
	WorkerId int
	JobID    int
	Output   int
}

func main() {

	totalWorkers := 3
	totalJobs := 20
	jobsChan := make(chan int, totalJobs)
	resultChan := make(chan Result, totalJobs)

	var wg sync.WaitGroup
	for i := 1; i <= totalWorkers; i++ {
		wg.Add(1)
		go worker(i, jobsChan, resultChan, &wg)
	}

	for j := 1; j <= totalJobs; j++ {
		jobsChan <- j
	}
	close(jobsChan) //if i will not close this channel worker will blocks for forever

	go func() {
		wg.Wait()
		close(resultChan)
	}()

	for result := range resultChan {
		fmt.Printf("Job %d prcoess by Worker %d -- Result  = %d\n",
			result.JobID,
			result.WorkerId,
			result.Output,
		)
	}
}

// func main() {
// 	wg := sync.WaitGroup{}
// 	totalWorkers := 5
// 	totalJobs := 50

// 	jbch := make(chan int, totalJobs)
// 	results := make(chan int, totalJobs)

// 	for i := 0; i < totalWorkers; i++ {
// 		wg.Add(1)
// 		go worker(&wg, jbch, results)
// 	}

// 	// send jobs
// 	for i := 1; i <= totalJobs; i++ {
// 		jbch <- i
// 	}
// 	close(jbch)

// 	// close results after workers finish
// 	go func() {
// 		wg.Wait()
// 		close(results)
// 	}()

// 	for result := range results {
// 		fmt.Println(result)
// 	}
// }

// func worker(wg *sync.WaitGroup, jbch <-chan int, result chan<- int) {
// 	defer wg.Done()

// 	for j := range jbch {
// 		result <- j * 2
// 	}
// }
