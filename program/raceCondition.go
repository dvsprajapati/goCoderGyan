package main

import (
	"fmt"
	"sync"
)

//  Race Condition Example (Interview Favorite ⚠️)

func main() {
	counter := 0
	wg := sync.WaitGroup{}

	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			counter++ // unsafe
		}()
	}

	wg.Wait()
	fmt.Println(counter)
}

// Fix using Mutex:
// var mu sync.Mutex
// mu.Lock()
// counter++
// mu.Unlock()
