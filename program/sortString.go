package main

import (
	"fmt"
	"sort"
)

func main() {
	str := "dacbyhed"

	fmt.Println("String: 'dacbyhed'")
	fmt.Println("Length:", len(str))

	// Method 1: Alphabetical order
	runes1 := []rune(str) // // Convert string to slice of runes
	sort.Slice(runes1, func(i, j int) bool {
		return runes1[i] < runes1[j]
	})
	fmt.Println("\n1. Alphabetical order:", string(runes1))

	// Method 2: Reverse alphabetical order
	runes2 := []rune(str)
	sort.Slice(runes2, func(i, j int) bool {
		return runes2[i] > runes2[j]
	})
	fmt.Println("2. Reverse alphabetical:", string(runes2))

	// Method 3: Sort by frequency (most frequent first)
	charCount := make(map[rune]int)
	for _, char := range str {
		charCount[char]++
	}

	// Create slice of structs for sorting by frequency
	type CharFreq struct {
		Char  rune
		Count int
	}

	charFreqs := make([]CharFreq, 0, len(charCount))
	for char, count := range charCount {
		charFreqs = append(charFreqs, CharFreq{Char: char, Count: count})
	}

	// Sort by frequency (descending), then by character (ascending)
	sort.Slice(charFreqs, func(i, j int) bool {
		if charFreqs[i].Count == charFreqs[j].Count {
			return charFreqs[i].Char < charFreqs[j].Char
		}
		return charFreqs[i].Count > charFreqs[j].Count
	})

	fmt.Println("3. By frequency (most frequent first):")
	for _, cf := range charFreqs {
		fmt.Printf("   '%c' (%d times)\n", cf.Char, cf.Count)
	}
}
