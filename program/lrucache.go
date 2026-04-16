package main

import "fmt"

type Node struct {
	key, value int
	prev, next *Node
}

type LRUCache struct {
	capacity int
	cache    map[int]*Node
	head     *Node
	tail     *Node
}

func Constructor(cap int) *LRUCache {
	head := &Node{}
	tail := &Node{}
	head.next = tail
	tail.prev = head

	return &LRUCache{
		capacity: cap,
		cache:    make(map[int]*Node),
		head:     head,
		tail:     tail,
	}
}

func (l *LRUCache) Get(key int) int {
	if node, ok := l.cache[key]; ok {
		l.moveToFront(node)
		return node.value
	}
	return -1
}

func (l *LRUCache) Put(key int, value int) {
	if node, ok := l.cache[key]; ok {
		node.value = value
		l.moveToFront(node)
		return
	}

	if len(l.cache) == l.capacity {
		lru := l.tail.prev
		l.remove(lru)
		delete(l.cache, lru.key)
	}

	newNode := &Node{key: key, value: value}
	l.cache[key] = newNode
	l.addToFront(newNode)
}

func (l *LRUCache) addToFront(node *Node) {
	node.next = l.head.next
	node.prev = l.head
	l.head.next.prev = node
	l.head.next = node
}

func (l *LRUCache) remove(node *Node) {
	node.prev.next = node.next
	node.next.prev = node.prev
}

func (l *LRUCache) moveToFront(node *Node) {
	l.remove(node)
	l.addToFront(node)
}

func main() {
	lru := Constructor(2)

	lru.Put(1, 10)
	lru.Put(2, 20)

	fmt.Println(lru.Get(1)) // 10

	lru.Put(3, 30)          // evicts key 2
	fmt.Println(lru.Get(2)) // -1

	lru.Put(4, 40)          // evicts key 1
	fmt.Println(lru.Get(1)) // -1
	fmt.Println(lru.Get(3)) // 30
	fmt.Println(lru.Get(4)) // 40
}
