package main

import "fmt"

func main() {
	ch := make(chan int)
	go fib(10, ch)
	for i := range ch {
		fmt.Print(i, " ")
	}
}

func fib(n int, ch chan int) {
	a, b := 0, 1
	for i := 0; i < n; i++ {
		ch <- a
		a, b = b, a+b
	}
	close(ch)
}
