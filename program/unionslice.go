// UNION of two slice

package main

import "fmt"

func main() {

	sl1 := []int{1, 2, 3, 4}
	sl2 := []int{3, 4, 5, 6}

	union := unionSlice(sl1, sl2)

	fmt.Println("Union Slice:", union)

}

func unionSlice(sl1 []int, sl2 []int) []int {
	m := make(map[int]bool)

	for _, v := range sl1 {
		m[v] = true
	}

	for _, v := range sl2 {
		m[v] = true
	}
	result := []int{}
	for k := range m {
		result = append(result, k)
	}
	return result

}
