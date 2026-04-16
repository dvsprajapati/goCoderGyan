package main

import (
	"fmt"
	"sync"
	"time"
)

// func worker(url string) string {
// 	time.Sleep(time.Millisecond * 10)
// 	fmt.Printf("Image Processed %s\n", url)
// 	return url
// }

// syncronus code
// func main() {
// 	startTime := time.Now()
// 	result1 := worker("Image_1.png")
// 	result2 := worker("Image_2.png")
// 	result3 := worker("Image_3.png")

// 	fmt.Println("Result1:", result1)
// 	fmt.Println("Result2:", result2)
// 	fmt.Println("Result3:", result3)

// 	fmt.Printf("it took %s ms.\n", time.Since(startTime))
// }

// concurrency code
// when we used go keyword for concurrency for any method we can not return any value
// main go routine exit before worker go routine execute.

// func worker(url string) {
// 	time.Sleep(time.Millisecond * 10)
// 	fmt.Printf("Image Processed %s\n", url)
// }

// func main() {
// 	// wg := sync.WaitGroup
// 	startTime := time.Now()
// 	go worker("Image_1.png")
// 	go worker("Image_2.png")
// 	go worker("Image_3.png")

// 	fmt.Printf("it took %s ms.\n", time.Since(startTime))
// }

// using wait group we syncronize goroutine
func worker(url string, wg *sync.WaitGroup, resultChan chan<- string) {
	defer wg.Done()
	// time.Sleep(time.Millisecond * 10)

	fmt.Printf("Image Processed:%s\n", url)
	resultChan <- url
}

func main() {
	var wg sync.WaitGroup
	resultChan := make(chan string, 5)
	startTime := time.Now()

	wg.Add(5)
	go worker("Image_1.png", &wg, resultChan)
	go worker("Image_2.png", &wg, resultChan)
	go worker("Image_3.png", &wg, resultChan)
	go worker("Image_4.png", &wg, resultChan)
	go worker("Image_5.png", &wg, resultChan)

	go func() {
		wg.Wait()
		close(resultChan)
	}()
	// wg.Wait()
	// close(resultChan)
	for result := range resultChan {
		fmt.Printf("Received::%s\n", result)
	}

	fmt.Printf("it took %s ms.\n", time.Since(startTime))
}
