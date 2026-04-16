package main

import (
	"fmt"
	"time"
)

func worker(id int) {
	fmt.Printf("Worker %d starting\n", id)
	time.Sleep(time.Second)
	fmt.Printf("Worker %d done\n", id)
}

func main() {
	// Problem: Main exits before goroutines finish
	for i := 1; i <= 5; i++ {
		go worker(i)
	}

	// This sleep is unreliable!
	time.Sleep(2 * time.Second)
	fmt.Println("Main completed")

	/* Output is unpredictable:
	   Worker 1 starting
	   Worker 2 starting
	   Worker 3 starting
	   Worker 4 starting
	   Worker 5 starting
	   Main completed
	   Worker 3 done  // Might not finish!
	   Worker 1 done
	   Worker 4 done
	*/
}
