package main

import "fmt"

func main() {
	input := []int{1, 2, 3, 4}
	ch := make(chan int, 2)
	go sum(input[:2], ch)
	go sum(input[2:], ch)

	fmt.Println("output:", <-ch+<-ch)
}

func sum(nums []int, ch chan int) {
	total := 0
	for _, n := range nums {
		total += n
	}
	ch <- total
}
