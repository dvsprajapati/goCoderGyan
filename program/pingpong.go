package main

import (
	"fmt"
	"time"
)

func main() {
	// Create a channel for passing the "ball"
	ball := make(chan string)

	// Ping player
	go func() {
		for {
			// Wait for the ball
			message := <-ball
			fmt.Println("Ping:", message)

			// Hit it back after a delay
			time.Sleep(100 * time.Millisecond)
			ball <- "pong"
		}
	}()

	// Pong player
	go func() {
		for {
			// Wait for the ball
			message := <-ball
			fmt.Println("Pong:", message)

			// Hit it back after a delay
			time.Sleep(100 * time.Millisecond)
			ball <- "ping"
		}
	}()

	// Start the game by serving the ball
	ball <- "ping"

	// Let them play for a while
	time.Sleep(2 * time.Second)

	// Game over
	fmt.Println("Game Over!")
}
