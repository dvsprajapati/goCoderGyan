package main

import (
	"fmt"
)

func isPalindrome(s string) bool {
	r := []rune(s) // handle Unicode properly
	i, j := 0, len(r)-1

	for i < j {
		if r[i] != r[j] {
			return false
		}
		i++
		j--
	}
	return true
}

func main() {
	input := "aca"

	if isPalindrome(input) {
		fmt.Println("Palindrome")
	} else {
		fmt.Println("Not Palindrome")
	}
}
