package main

import (
	"fmt"
	"time"
)

//Write a Go program that:
//Starts two concurrent tasks:
//One produces numbers from 1 to 5 with a delay of 500ms between each
//Another produces numbers from 11 to 15 with a delay of 700ms between each
//The main routine should continuously receive and print values as they arrive
//The program should stop if:
//Both producers have finished, OR
//No data is received for 2 seconds
//Ensure the program exits cleanly without deadlocks

func main() {
	ch := make(chan string)

	go func() {
		for i := 1; i <= 5; i++ {
			ch <- fmt.Sprintf("Num %d:", i)
			time.Sleep(time.Millisecond * 500)
		}
	}()

	go func() {
		for i := 11; i <= 15; i++ {
			ch <- fmt.Sprintf("Num %d:", i)
			time.Sleep(time.Millisecond * 700)
		}
	}()

	timeout := time.After(2 * time.Second)
	for {
		select {
		case msg := <-ch:
			fmt.Println(msg)
		case <-timeout:
			fmt.Println("Data not available due to more than 2 sec")
			close(ch)
			return
		}
	}
}
