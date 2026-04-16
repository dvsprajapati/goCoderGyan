/**
The fan-out/fan-in pattern helps distribute work among multiple goroutines and
then combine their results.

Fan-out: Launch multiple goroutines to process data concurrently.
EX : we collect money from multiple transactions simultenously

Fan-in: Combine multiple go routine result into a single channel.
EX: we have one ctx.done method where we collect all the results from multiple go routines

**** Maximizes throughput by parallelizing data processing.
**** Common in pipelines, data streaming, and background task processing.


*/

// Problem:
// Split tasks into multiple goroutines and combine output.

package main

import (
	"fmt"
	"sync"
)

func square(n int, out chan<- int, wg *sync.WaitGroup) {
	defer wg.Done()
	out <- n * n
}

func main() {
	nums := []int{2, 4, 6, 8}

	out := make(chan int, len(nums))
	var wg sync.WaitGroup

	for _, n := range nums {
		wg.Add(1)
		go square(n, out, &wg)
	}

	wg.Wait()
	close(out)

	for v := range out {
		fmt.Println(v)
	}
}
	