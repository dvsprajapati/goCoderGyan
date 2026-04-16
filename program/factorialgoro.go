package main

import "fmt"

func main() {
	ch := make(chan int)
	n := 5
	go facto(n, ch)

	result := 1

	// for v := range ch {
	// 	result = result * v
	// }

	for i := 2; i <= n; i++ {
		result = result * <-ch
	}

	fmt.Println("Value", result)

}

func facto(n int, ch chan int) {
	for i := 2; i <= n; i++ {
		ch <- i
	}
	//close(ch)
}
