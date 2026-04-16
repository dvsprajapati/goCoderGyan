package main

import (
	"fmt"
)
//1
// 2->1 = n

// 2-1-3

type Node struct {
	Value int
	Next  *Node
}

// NewNode creates a new node with the given value.
func NewNode(value int) *Node {
	return &Node{Value: value}
}

func (n *Node) InsertAtBegining(value int) *Node {
	newNode := NewNode(value)
	newNode.Next = n

	return newNode
}

func (n *Node) InsertAtEnd(value int) {
	newNode := NewNode(value)
	current := n
	for current.Next != nil {
		current = current.Next
	}
	current.Next = newNode
}

func (n *Node) PrintAll() {
	current := n
	for current != nil {
		fmt.Print(current.Value, " ")
		current = current.Next
	}
}

func (n *Node) Reverse() *Node {
	current := n
	var prev *Node

	for current != nil {
		tempCurNext := current.Next
		current.Next = prev
		prev = current
		current = tempCurNext
	}
	return prev
}

func main() {
	fmt.Println("Hello, World of Linked List!")

	// head := NewNode(100)
	// head.InsertAtEnd(50)
	// head.InsertAtEnd(60)
	// head.InsertAtEnd(70)
	// head.InsertAtEnd(80)

	// head.PrintAll()

	// newHead := head.Reverse()
	// fmt.Println("After reversal", newHead)
	// newHead.PrintAll()

	// head := NewNode(100)

	// head = head.InsertAtBegining(10) // must reassign
	// head = head.InsertAtBegining(5)

	// head.InsertAtEnd(50)
	// head.InsertAtEnd(60)

	// head.PrintAll()
}
