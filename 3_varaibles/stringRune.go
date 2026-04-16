

package main

import "fmt"

func main() {
	s := "हाय"
	fmt.Println(len(s)) // 6 bytes (not 2 chars)
	fmt.Println(s[0])   // gives first BYTE, not full character

	s1 := "हाय"
	r := []rune(s1)
	fmt.Println(len(r))       // 2 (correct characters)
	fmt.Println(string(r[0])) // "ह"

	// Why rune is required (real use cases)
	// unicode safe slicing
	s2 := "हायGo"
	r1 := []rune(s2)
	fmt.Println(string(r1[0:2])) // "हाय"

	fmt.Println(len([]rune("नमस्ते"))) // correct count = 6
}
