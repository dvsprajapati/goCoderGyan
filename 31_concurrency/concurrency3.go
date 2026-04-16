package main

import (
	"fmt"
	"sync"
	"time"
)

// Worker pool pattern

type Result struct {
	Value string
	err   error
}

// using wait group we syncronize goroutine
func worker(jobsChan chan string, resultChan chan<- Result, wg *sync.WaitGroup) {
	defer wg.Done()
	for job := range jobsChan {
		time.Sleep(time.Millisecond * 50)
		// fmt.Printf("Image Processed:%s\n", job)
		resultChan <- Result{
			Value: job,
			err:   nil,
		}
	}
	fmt.Println("Working shutting down")
}

func main() {
	jobs := []string{
		"Image_1.png",
		"Image_2.png",
		"Image_3.png",
		"Image_4.png",
		"Image_5.png",
		"Image_6.png",
		"Image_7.png",
		"Image_8.png",
		"Image_9.png",
		"Image_10.png",
		"Image_11.png",
		"Image_12.png",
		"Image_13.png",
		"Image_14.png",
		"Image_15.png",
		"Image_16.png",
		"Image_17.png",
		"Image_18.png",
		"Image_19.png",
		"Image_20.png",
	}
	var wg sync.WaitGroup

	totalWorkers := 5
	resultChan := make(chan Result, len(jobs))
	jobsChan := make(chan string, len(jobs))

	startTime := time.Now()

	for i := 1; i <= totalWorkers; i++ {
		wg.Add(1)
		go worker(jobsChan, resultChan, &wg)
	}

	// send jobs
	for i := 0; i < len(jobs); i++ {
		jobsChan <- jobs[i]
	}
	close(jobsChan)

	// Wait for all workers to complete
	go func() {
		wg.Wait()
		close(resultChan)
	}()

	for result := range resultChan {
		fmt.Printf("jobs completed::%v\n", result)
	}
	fmt.Printf("it took %s ms.\n", time.Since(startTime))
}
