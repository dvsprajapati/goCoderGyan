package main

import (
	"fmt"
	"sync"
)

// Recursive/Reentrant Mutex Pattern

// Go's sync.Mutex is NOT reentrant (not recursive)
// This pattern shows how to create a reentrant mutex

type ReentrantMutex struct {
	mu        sync.Mutex
	owner     int // goroutine ID (simplified)
	recursion int
}

func (rm *ReentrantMutex) Lock(goroutineID int) {
	rm.mu.Lock()
	defer rm.mu.Unlock()

	if rm.owner == goroutineID {
		rm.recursion++
		return
	}

	// Wait for the lock
	for rm.owner != 0 {
		rm.mu.Unlock()
		rm.mu.Lock()
	}

	rm.owner = goroutineID
	rm.recursion = 1
}

func (rm *ReentrantMutex) Unlock(goroutineID int) {
	rm.mu.Lock()
	defer rm.mu.Unlock()

	if rm.owner != goroutineID {
		panic("unlock of unowned mutex")
	}

	rm.recursion--
	if rm.recursion == 0 {
		rm.owner = 0
	}
}

// Example of where reentrant mutex would be useful
type TreeNode struct {
	value    int
	children []*TreeNode
	mu       sync.Mutex // This would deadlock if we try to lock recursively
}

func (n *TreeNode) Sum() int {
	n.mu.Lock()
	defer n.mu.Unlock()

	total := n.value

	// If we try to lock children here, we'd need reentrant mutex
	for _, child := range n.children {
		// child.mu.Lock() // This would cause deadlock with current approach
		total += child.value
		// child.mu.Unlock()
	}

	return total
}

func main() {
	// Simple demonstration
	fmt.Println("Warning: Go's sync.Mutex is not reentrant!")
	fmt.Println("Attempting to lock recursively will cause deadlock")

	var mu sync.Mutex

	mu.Lock()
	fmt.Println("Acquired lock first time")

	// This would deadlock!
	// mu.Lock() // Uncomment to see deadlock
	// fmt.Println("This never prints")
	// mu.Unlock()

	mu.Unlock()
	fmt.Println("Released lock")

	// Alternative: Restructure code to avoid needing reentrant locks
	fmt.Println("\nBetter approach: Restructure to avoid reentrant locks")
}
