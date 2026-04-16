package main

import "fmt"

func main() {

	s := []int{1, 2, 3}
	m := map[string]int{"a": 1}

	modifySlice(s)
	modifyMap(m)

	fmt.Println("slice:", s)
	fmt.Println("map:", m)
}

func modifySlice(s []int) {
	s = append(s, 4) // local change // if need to change in main used pointer or return slice from function
}

func modifyMap(m map[string]int) {
	// local change in map no need to return here another map intilized its another local copy.
	// once you comment this line its affect to same map which passed from main function and also affect to main map.
	m = make(map[string]int)
	m["a"] = 100
}
