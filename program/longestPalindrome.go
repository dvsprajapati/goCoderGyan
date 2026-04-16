//Longest Palindromic Substring using Goroutines , structs and Channels
//Given a string s, find the longest substring which is a palindrome.

//Input: "aacabdkacaa"
//Output: "aca"

//Input: "babab"
//Output: "bab"

package main

import "fmt"

type PalResult struct {
	Len int
	Sub string
}

func expand(s string, l, r int) string {
	for l >= 0 && r < len(s) && s[l] == s[r] {
		l--
		r++
	}
	return s[l+1 : r]
}

func worker(s string, i int, ch chan PalResult) {
	// odd length
	p1 := expand(s, i, i)
	ch <- PalResult{Len: len(p1), Sub: p1}

	// even length
	p2 := expand(s, i, i+1)
	ch <- PalResult{Len: len(p2), Sub: p2}
}

func longestPalindrome(s string) string {
	if len(s) == 0 {
		return ""
	}

	ch := make(chan PalResult)

	// start goroutines
	for i := 0; i < len(s); i++ {
		go worker(s, i, ch)
	}

	best := ""

	// total results = 2 * len(s)
	for i := 0; i < 2*len(s); i++ {
		res := <-ch
		if res.Len > len(best) {
			best = res.Sub
		}
	}

	return best
}

func main() {
	input := "babd"
	fmt.Println("Input:", input)
	fmt.Println("Longest Palindrome:", longestPalindrome(input))
}

// using channel , wait group

// package main

// import (
// 	"fmt"
// 	"sync"
// )

// type PalResult struct {
// 	Len int
// 	Sub string
// }

// func expand(s string, l, r int) string {
// 	for l >= 0 && r < len(s) && s[l] == s[r] {
// 		l--
// 		r++
// 	}
// 	return s[l+1 : r]
// }

// func worker(s string, i int, ch chan<- PalResult, wg *sync.WaitGroup) {
// 	defer wg.Done()

// 	// odd length palindrome
// 	p1 := expand(s, i, i)
// 	ch <- PalResult{Len: len(p1), Sub: p1}

// 	// even length palindrome
// 	p2 := expand(s, i, i+1)
// 	ch <- PalResult{Len: len(p2), Sub: p2}
// }

// func longestPalindrome(s string) string {
// 	if len(s) == 0 {
// 		return ""
// 	}

// 	ch := make(chan PalResult)
// 	var wg sync.WaitGroup

// 	// Start goroutines
// 	for i := 0; i < len(s); i++ {
// 		wg.Add(1)
// 		go worker(s, i, ch, &wg)
// 	}

// 	// Close channel after all goroutines finish
// 	go func() {
// 		wg.Wait()
// 		close(ch)
// 	}()

// 	best := ""

// 	// Read results until channel is closed
// 	for res := range ch {
// 		if res.Len > len(best) {
// 			best = res.Sub
// 		}
// 	}

// 	return best
// }

// func main() {
// 	input := "babd"
// 	fmt.Println("Input:", input)
// 	fmt.Println("Longest Palindrome:", longestPalindrome(input))
// }
