// Given an array nums of distinct integers, return all the possible permutations. You can return
// the answer in any order.
// Input: nums = [1,2,3]
// Output: [[1,2,3],[1,3,2],[2,1,3],[2,3,1],[3,1,2],[3,2,1]]

package main

import "fmt"

func permute(a []int, i int) {
	if i == len(a) {
		fmt.Println(a)
		return
	}

	for j := i; j < len(a); j++ {
//		fmt.Println("start loop", i, j)
		a[i], a[j] = a[j], a[i]
		permute(a, i+1)
		a[i], a[j] = a[j], a[i]
//		fmt.Println("end loop", i, j)
	}
}

func main() {
	permute([]int{1, 2, 3}, 0)
}
