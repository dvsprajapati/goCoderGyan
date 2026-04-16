package main

import (
	"fmt"
	"time"
)

//Using goroutines, create two functions—one for printing even and one for printing odd—and print the sequence from 1 to 10 in sync.

func main() {
	oddCh := make(chan int)
	evenCh := make(chan int)

	go PrintOdd(oddCh, evenCh)
	go PrintEven(oddCh, evenCh)

	oddCh <- 1

	time.Sleep(time.Second * 5)

}

func PrintOdd(oddCh, evenCh chan int) {
	for i := 1; i <= 9; i += 2 {
		<-oddCh
		fmt.Println(i)
		evenCh <- 1 
		
	}
}

func PrintEven(oddCh, evenCh chan int) {
	for i := 2; i <= 10; i += 2 {
		<-evenCh
		fmt.Println(i)
		oddCh <- 1
	}

}
