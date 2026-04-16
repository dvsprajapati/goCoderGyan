package main

import "fmt"

func main() {
	arr := []int{10, 5, 20, 8, 15}
	max1, max2 := -1<<31, -1<<31

	for _, v := range arr {
		if v > max1 {
			max2 = max1
			max1 = v
		} else if v > max2 && v != max1 {
			max2 = v
		}
	}
	fmt.Println("Second Largest:", max2)

}
