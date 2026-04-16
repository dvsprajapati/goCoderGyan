package main

import (
	"fmt"
	"sort"
)

// Input: ["eat","tea","tan","ate","nat","bat"]
// Output: [["eat","tea","ate"],["tan","nat"],["bat"]]

func main() {
	strs := []string{"eat", "tea", "tan", "ate", "nat", "bat"}

	// Method 1
	result1 := groupAnagramsSorted(strs)
	fmt.Println("Method 1 (Sorted):", result1)

	// Method 2
	result2 := groupAnagramsCount(strs)
	fmt.Println("Method 2 (Char Count):", result2)
}

func groupAnagramsSorted(strs []string) [][]string {
	groups := make(map[string][]string)

	for _, str := range strs {
		chars := []rune(str)
		sort.Slice(chars, func(i, j int) bool {
			return chars[i] < chars[j]
		})
		key := string(chars)
		groups[key] = append(groups[key], str)
	}
	fmt.Println(groups)

	result := make([][]string, 0, len(groups))
	for _, group := range groups {
		result = append(result, group)
	}
	return result
}

func groupAnagramsCount(strs []string) [][]string {
	groups := make(map[[26]int][]string)

	for _, str := range strs {
		var count [26]int
		for _, ch := range str {
			count[ch-'a']++
		}
		groups[count] = append(groups[count], str)
	}

	result := make([][]string, 0, len(groups))
	for _, group := range groups {
		result = append(result, group)
	}
	return result
}
