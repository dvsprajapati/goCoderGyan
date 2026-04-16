package main

import (
	"fmt"
)

// func main() {
// 	emailChan := make(chan string, 100)

// 	emailChan <- "1@example.com"
// 	emailChan <- "2@example.com"

// 	fmt.Println(<-emailChan)
// 	fmt.Println(<-emailChan)
// }

func emailSender(emailChan <-chan string, done chan<- bool) {
	defer func() { done <- true }()
	for email := range emailChan {
		fmt.Println("Sending email to:", email)
		// time.Sleep(time.Millisecond)
	}
}

func main() {

	emailChan := make(chan string, 100)
	done := make(chan bool)

	go emailSender(emailChan, done)
	for i := 1; i <= 100; i++ {
		emailChan <- fmt.Sprintf("%d@gmail.com", i)
	}
	fmt.Println("Done sending")
	// this is important to close channel
	close(emailChan)
	<-done
}
