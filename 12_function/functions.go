package main

import "fmt"

// Variadic function - accepts variable number of arguments
func main() {
	// result := add(5, 3)
	// fmt.Println("result:", result)

	lang1, lang2, lang3 := getLanguages()

	fmt.Println(lang1, lang2, lang3)
}

// func add(a int, b int) int {
// 	return a + b
// }

// return differnt return type
func getLanguages() (string, string, bool) {
	return "golang", "Javascript", false
}
