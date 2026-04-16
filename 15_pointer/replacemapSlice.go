package main

import "fmt"

func main() {
	// Need pointer to replace entire value
	var data []int
	initialize(&data) // Need pointer to assign new slice
	fmt.Println(data)

	var config map[string]string
	loadConfig(&config) // Need pointer to assign new map
	fmt.Println(config)
}

func initialize(slicePtr *[]int) {
	*slicePtr = []int{1, 2, 3} // Replace entire slice
}

func loadConfig(configPtr *map[string]string) {
	*configPtr = map[string]string{"key": "dvs"} // Replace entire map
}
