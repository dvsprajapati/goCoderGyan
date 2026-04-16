package main

import "fmt"

//LIFO
type stack[T any] struct {
	elements []T
}

func main() {
	myStack := stack[string]{
		elements: []string{"golang", "JavaScript", "NodeJs"},
	}

	fmt.Println(myStack)
}
