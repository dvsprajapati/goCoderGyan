package main

import (
	"fmt"
	"sync"
	"time"
)

// using wait group we syncronize goroutine
func worker(url string, wg *sync.WaitGroup, resultChan chan<- string) {
	defer wg.Done()
	fmt.Printf("Image Processed:%s\n", url)
	resultChan <- url
}

// func main() {
// 	var wg sync.WaitGroup
// 	resultChan := make(chan string, 5)
// 	startTime := time.Now()

// 	wg.Add(5)
// 	go worker("Image_1.png", &wg, resultChan)
// 	go worker("Image_2.png", &wg, resultChan)
// 	go worker("Image_3.png", &wg, resultChan)
// 	go worker("Image_4.png", &wg, resultChan)
// 	go worker("Image_5.png", &wg, resultChan)
// 	wg.Wait()

// 	for i := 0; i < len(resultChan); i++ {
// 		result := <-resultChan
// 		fmt.Printf("Received::%s\n", result)
// 	}
// 	fmt.Printf("it took %s ms.\n", time.Since(startTime))
// }

// output:
// Image Processed:Image_5.png
// Image Processed:Image_1.png
// Image Processed:Image_2.png
// Image Processed:Image_3.png
// Image Processed:Image_4.png
// Received::Image_5.png
// Received::Image_1.png
// Received::Image_2.png

// In output you can found any 2 image missing based on go routine.

// The issue is that len(resultChan) changes as you read from the channel!
// Let me explain what's happening:

// The Problem
// Your loop condition i < len(resultChan) is re-evaluated on each iteration:
// 1. Initial: len(resultChan) = 5, loop runs with i < 5
// 2. After 1st read: len(resultChan) = 4, loop continues with i = 1 < 4
// 3. After 2nd read: len(resultChan) = 3, loop continues with i = 2 < 3
// 4. After 3rd read: len(resultChan) = 2, loop stops because i = 3 is NOT < 2

// So you only process 3 out of 5 items!

// Below is Fixed:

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
	wg.Wait()

	// Store the length BEFORE looping
	channelLength := len(resultChan)

	for i := 0; i < channelLength; i++ {
		result := <-resultChan
		fmt.Printf("Received::%s\n", result)
	}

	// also we can used while type loop
	// Keep reading until channel is empty

	// for len(resultChan) > 0 {
	// 	result := <-resultChan
	// 	fmt.Printf("Received::%s\n", result)
	// }
	fmt.Printf("it took %s ms.\n", time.Since(startTime))
}
