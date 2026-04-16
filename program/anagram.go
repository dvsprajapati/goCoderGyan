// Two strings are anagrams if they have the same characters with same frequency (order can be different).
// Example:
// "listen" and "silent" ✅ anagram
// "rat" and "car" ❌ not anagram

package main

import "fmt"

func isAnagram(s string, t string) bool {
	if len(s) != len(t) {
		return false
	}

	count := make(map[rune]int)

	for _, ch := range s {
		count[ch]++
	}

	for _, ch := range t {
		count[ch]--
		if count[ch] < 0 {
			return false
		}
	}

	return true
}

func main() {
	fmt.Println(isAnagram("listen", "silent")) // true
	fmt.Println(isAnagram("rat", "car"))       // false
}
