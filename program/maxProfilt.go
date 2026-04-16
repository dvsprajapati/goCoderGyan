package main

import "fmt"

func maxProfit(arr []int) int {
	if len(arr) == 0 {
		return 0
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
		fmt.Println(currentPrice, minPrice, maxProfit)
	}
	return maxProfit
}

func main() {
	arr := []int{7, 1, 5, 3, 6, 4}
	fmt.Println(maxProfit(arr)) // 5
}
