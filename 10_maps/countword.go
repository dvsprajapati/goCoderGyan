package main

import (
	"fmt"
	"sort"
	"strings"
)

func main() {

	text := "Go, often referred to as Golang, is an open-source, statically-typed, compiled programming language developed by Google in 2007 and publicly released in 2009.  Designed for simplicity, efficiency, and scalability, Go is ideal for building high-performance systems, cloud services, microservices, and command-line tools."

	// 1. Split the text into words
	words := strings.Fields(strings.ToLower(text))

	fmt.Println(words)

	// 2. create a map to store word count
	wordsCounts := make(map[string]int)
	wordsstr := strings.Fields(text) // split by spaces
	for _, word := range wordsstr {
		word = strings.Trim(word, ".,!?")
		word = strings.ToLower(word) // optional: normalize

		wordsCounts[word]++
	}
	fmt.Println(wordsCounts)

	// find the most frequent word
	maxCount := 0
	var mostFrequentWord string

	for word, count := range wordsCounts {
		if count > maxCount {
			maxCount = count
			mostFrequentWord = word
		}
	}
	fmt.Printf("\n Most Frequent word: %s {count:%d}\n", mostFrequentWord, maxCount)

	type wordFreq struct {
		word  string
		count int
	}
	// sort words by frequency
	var wfSlice []wordFreq
	for word, count := range wordsCounts {
		wfSlice = append(wfSlice, wordFreq{word: word, count: count})
	}

	sort.Slice(wfSlice, func(i, j int) bool {
		return wfSlice[i].count > wfSlice[j].count
	})

	fmt.Println("\n Words sorted by frquency", wfSlice)

	// print top 5 most frequent words
	fmt.Println("\n Top 5 most frequent words:")
	for i := 0; i < 5 && i < len(wfSlice); i++ {
		fmt.Printf("%s:%d\n", wfSlice[i].word, wfSlice[i].count)
	}
}
