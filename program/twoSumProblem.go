// this is classic Two Sum problem.

// Input

// nums = [2,9,10,5,8]
// target = 19

// ✅ 9 + 10 = 19
// Indexes are: [1, 2]

package main

import (
	"fmt"
	"sort"
)

func twoSum(nums []int, target int) []int {
	m := make(map[int]int) // value -> index

	for i, v := range nums {
		need := target - v
		if idx, ok := m[need]; ok {
			return []int{idx, i}
		}
		m[v] = i
	}
	return []int{}
}

func main() {
	nums := []int{2, 9, 10, 5, 8}
	target := 19

	fmt.Println(twoSum(nums, target)) // [1 2]

	// second solution
	left, right := 0, len(nums)-1
	sort.Ints(nums)
	for left < right {
		sum := nums[left] + nums[right]
		if sum == target {
			fmt.Println("Index:", left, right)
			fmt.Println("value:", nums[left], nums[right])
			left++
			right--
		} else if sum < target {
			left++
		} else {
			right--
		}
	}
}
