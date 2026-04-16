package main

import "fmt"

func maxProfit(arr []int, resultCh chan<- int) {
	if len(arr) == 0 {
		resultCh <- 0
		return
	}
	minPrice := arr[0]
	maxProfit := 0

	for _, currentPrice := range arr {
		if currentPrice < minPrice {
			minPrice = currentPrice
		}

		profit := currentPrice - minPrice
		if profit > maxProfit {
			maxProfit = profit

		}
	}
	resultCh <- maxProfit
}

func main() {
	arr := []int{7, 1, 5, 3, 6, 4}
	resultCh := make(chan int)
	go maxProfit(arr, resultCh)
	result := <-resultCh
	fmt.Println(result) // 5
}
