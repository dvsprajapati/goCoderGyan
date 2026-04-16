// write a program fund first list char from string "hellohworld"

package main

import "fmt"

func main() {
	str := "hellohworld"

	// Count all character occurrences
	charCount := make(map[rune]int)
	for _, char := range str {
		charCount[char]++
	}
	fmt.Println(charCount)
	// Find first character with count = 1
	fmt.Println("String:", str)
	fmt.Println("\nFinding first non-repeating character:")

	for position, char := range str {
		if charCount[char] == 1 {
			fmt.Printf("First non-repeating character: '%c' at position %d\n",
				char, position)
			fmt.Println("First charactor", string(char), position) // string used for ASCII to string

			return
		}
	}

	fmt.Println("No non-repeating character found")
}
