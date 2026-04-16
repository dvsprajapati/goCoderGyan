// Given an array of intervals, merge all overlapping intervals.
// input: [[1,3],[2,6],[8,10],[15,18]]
// output: [[1,6],[8,10],[15,18]]

package main

import (
	"fmt"
	"sort"
)

func merge(intervals [][]int) [][]int {
	if len(intervals) == 0 {
		return [][]int{}
	}

	// 1) Sort by start time
	sort.Slice(intervals, func(i, j int) bool {
		return intervals[i][0] < intervals[j][0]
	})
	result := [][]int{}
	current := intervals[0]
	for i := 1; i < len(intervals); i++ {
		next := intervals[i]
		// Overlap case
		if next[0] <= current[1] {
			if next[1] > current[1] {
				current[1] = next[1] // extend end
			}
		} else {
			// No overlap
			result = append(result, current)
			current = next
		}
	}

	// Add last interval
	result = append(result, current)
	return result
}

func main() {
	input := [][]int{{2, 6}, {1, 3}, {8, 10}, {15, 18}}
	fmt.Println(merge(input))
}
