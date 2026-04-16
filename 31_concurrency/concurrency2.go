package main

import (
	"fmt"
	"sync"
	"time"
)

type Result struct {
	Value string
	err   error
}

// using wait group we syncronize goroutine
func worker(url string, wg *sync.WaitGroup, resultChan chan<- Result) {
	defer wg.Done()
	fmt.Printf("Image Processed:%s\n", url)
	resultChan <- Result{
		Value: url,
		err:   nil,
	}
}

func main() {
	var wg sync.WaitGroup
	resultChan := make(chan Result, 5)
	startTime := time.Now()

	urls := []string{
		"Image_1.png",
		"Image_2.png",
		"Image_3.png",
		"Image_4.png",
		"Image_5.png",
	}

	wg.Add(len(urls))
	// Launch workers for each URL
	for _, url := range urls {
		go worker(url, &wg, resultChan)
	}
	// Wait for all workers to complete
	go func() {
		wg.Wait()
		close(resultChan)
	}()

	for result := range resultChan {
		fmt.Printf("Received::%s\n", result)
	}
	fmt.Printf("it took %s ms.\n", time.Since(startTime))
}
