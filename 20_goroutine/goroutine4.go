package main

import (
	"fmt"
	"sync"
	"time"
)

func worker(id int, wg *sync.WaitGroup) {
	defer wg.Done() // Decrement counter when done
	fmt.Printf("Worker %d starting\n", id)
	time.Sleep(time.Second)
	fmt.Printf("Worker %d done\n", id)
}

func main() {
	var wg sync.WaitGroup

	for i := 1; i <= 5; i++ {
		wg.Add(1)
		go worker(i, &wg)
	}

	wg.Wait() // Block until counter is zero
	fmt.Println("All workers completed")

	/* Output (order may vary):
	   Worker 2 starting
	   Worker 5 starting
	   Worker 1 starting
	   Worker 3 starting
	   Worker 4 starting
	   Worker 5 done
	   Worker 2 done
	   Worker 3 done
	   Worker 1 done
	   Worker 4 done
	   All workers completed
	*/
}
