package main

import (
	"fmt"
)

// Generic Data Structures

// 1. Generic Stack
type Stack[T any] struct {
	items []T
}

func (s *Stack[T]) Push(item T) {
	s.items = append(s.items, item)
}

func (s *Stack[T]) Pop() (T, bool) {
	if len(s.items) == 0 {
		var zero T
		return zero, false
	}

	item := s.items[len(s.items)-1]
	s.items = s.items[:len(s.items)-1]
	return item, true
}

func (s *Stack[T]) Peek() (T, bool) {
	if len(s.items) == 0 {
		var zero T
		return zero, false
	}
	return s.items[len(s.items)-1], true
}

func (s Stack[T]) Len() int {
	return len(s.items)
}

// 2. Generic Linked List
type Node[T any] struct {
	value T
	next  *Node[T]
}

type LinkedList[T any] struct {
	head *Node[T]
}

func (ll *LinkedList[T]) Append(value T) {
	newNode := &Node[T]{value: value}

	if ll.head == nil {
		ll.head = newNode
		return
	}

	current := ll.head
	for current.next != nil {
		current = current.next
	}
	current.next = newNode
}

func (ll *LinkedList[T]) ToSlice() []T {
	var result []T
	current := ll.head

	for current != nil {
		result = append(result, current.value)
		current = current.next
	}

	return result
}

// 3. Generic Map (Dictionary)
type Dictionary[K comparable, V any] struct {
	data map[K]V
}

func NewDictionary[K comparable, V any]() *Dictionary[K, V] {
	return &Dictionary[K, V]{
		data: make(map[K]V),
	}
}

func (d *Dictionary[K, V]) Set(key K, value V) {
	d.data[key] = value
}

func (d *Dictionary[K, V]) Get(key K) (V, bool) {
	value, exists := d.data[key]
	return value, exists
}

func (d *Dictionary[K, V]) Delete(key K) {
	delete(d.data, key)
}

func (d *Dictionary[K, V]) Keys() []K {
	keys := make([]K, 0, len(d.data))
	for k := range d.data {
		keys = append(keys, k)
	}
	return keys
}

// 4. Generic Set
type Set[T comparable] struct {
	items map[T]struct{}
}

func NewSet[T comparable]() *Set[T] {
	return &Set[T]{
		items: make(map[T]struct{}),
	}
}

func (s *Set[T]) Add(item T) {
	s.items[item] = struct{}{}
}

func (s *Set[T]) Remove(item T) {
	delete(s.items, item)
}

func (s *Set[T]) Contains(item T) bool {
	_, exists := s.items[item]
	return exists
}

func (s *Set[T]) Size() int {
	return len(s.items)
}

func (s *Set[T]) Union(other *Set[T]) *Set[T] {
	result := NewSet[T]()

	for item := range s.items {
		result.Add(item)
	}

	for item := range other.items {
		result.Add(item)
	}

	return result
}

func main() {
	// Stack example
	fmt.Println("=== Generic Stack ===")
	stack := Stack[int]{}
	stack.Push(1)
	stack.Push(2)
	stack.Push(3)

	fmt.Println("Stack length:", stack.Len())

	if top, ok := stack.Peek(); ok {
		fmt.Println("Top element:", top)
	}

	for stack.Len() > 0 {
		val, _ := stack.Pop()
		fmt.Println("Popped:", val)
	}

	// Linked List example
	fmt.Println("\n=== Generic Linked List ===")
	list := LinkedList[string]{}
	list.Append("first")
	list.Append("second")
	list.Append("third")

	fmt.Println("List:", list.ToSlice())

	// Dictionary example
	fmt.Println("\n=== Generic Dictionary ===")
	dict := NewDictionary[string, int]()
	dict.Set("apple", 10)
	dict.Set("banana", 5)
	dict.Set("orange", 8)

	if value, exists := dict.Get("apple"); exists {
		fmt.Println("Apple quantity:", value)
	}

	fmt.Println("Keys:", dict.Keys())

	// Set example
	fmt.Println("\n=== Generic Set ===")
	set1 := NewSet[int]()
	set1.Add(1)
	set1.Add(2)
	set1.Add(3)

	set2 := NewSet[int]()
	set2.Add(3)
	set2.Add(4)
	set2.Add(5)

	union := set1.Union(set2)
	fmt.Println("Set1 contains 2?", set1.Contains(2))
	fmt.Println("Union size:", union.Size())
}
