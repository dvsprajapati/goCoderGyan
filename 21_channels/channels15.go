package main

import (
	"fmt"
	"time"
)

// Channel Timeouts and Heartbeats

func longOperation(done <-chan interface{}, duration time.Duration) <-chan string {
	result := make(chan string)
	go func() {
		defer close(result)

		select {
		case <-time.After(duration):
			result <- "Operation completed"
		case <-done:
			result <- "Operation cancelled"
		}
	}()
	return result
}

func heartbeat(done <-chan interface{}, pulseInterval time.Duration) <-chan interface{} {
	heartbeat := make(chan interface{})
	go func() {
		defer close(heartbeat)

		pulse := time.Tick(pulseInterval)

		for {
			select {
			case <-done:
				return
			case <-pulse:
				select {
				case heartbeat <- struct{}{}:
				default:
				}
			}
		}
	}()
	return heartbeat
}

func workerWithHeartbeat(
	done <-chan interface{},
	pulseInterval time.Duration,
	workDuration time.Duration,
) <-chan string {

	results := make(chan string)
	go func() {
		defer close(results)

		pulse := heartbeat(done, pulseInterval)

		for {
			select {
			case <-done:
				return
			case <-pulse:
				// Do work
				select {
				case <-done:
					return
				case <-time.After(workDuration):
					results <- "Work completed"
				}
			}
		}
	}()
	return results
}

func main() {
	// Timeout pattern
	fmt.Println("Timeout pattern:")
	done := make(chan interface{})
	defer close(done)

	select {
	case result := <-longOperation(done, 3*time.Second):
		fmt.Println(result)
	case <-time.After(2 * time.Second):
		fmt.Println("Operation timed out!")
	}

	// Heartbeat pattern
	fmt.Println("\nHeartbeat pattern:")
	done2 := make(chan interface{})
	go func() {
		time.Sleep(5 * time.Second)
		close(done2)
	}()

	heartbeatStream := heartbeat(done2, 500*time.Millisecond)
	workStream := workerWithHeartbeat(done2, 1*time.Second, 2*time.Second)

	for {
		select {
		case _, ok := <-heartbeatStream:
			if !ok {
				return
			}
			fmt.Println("💓 Heartbeat")
		case result, ok := <-workStream:
			if !ok {
				return
			}
			fmt.Println("✅", result)
		}
	}
}
