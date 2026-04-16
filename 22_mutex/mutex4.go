package main

import (
	"fmt"
	"sync"
)

// 3. Common Mutex Patterns
// Pattern 1: Protecting Shared Data

type SafeCounter struct {
	counts map[string]int
	mu     sync.Mutex
}

func NewSafeCounter() *SafeCounter {
	return &SafeCounter{
		counts: make(map[string]int),
	}
}

func (sc *SafeCounter) Increment(key string) {
	sc.mu.Lock()
	defer sc.mu.Unlock()

	sc.counts[key]++
}

func (sc *SafeCounter) Value(key string) int {
	sc.mu.Lock()
	defer sc.mu.Unlock()

	return sc.counts[key]
}

func (sc *SafeCounter) GetAll() map[string]int {
	sc.mu.Lock()
	defer sc.mu.Unlock()

	// Return a copy to avoid exposing internal map
	result := make(map[string]int)
	for k, v := range sc.counts {
		result[k] = v
	}
	return result
}

// Embedded mutex pattern
type Cache struct {
	sync.RWMutex
	items map[string]interface{}
}

func NewCache() *Cache {
	return &Cache{
		items: make(map[string]interface{}),
	}
}

func (c *Cache) Set(key string, value interface{}) {
	c.Lock()
	defer c.Unlock()
	c.items[key] = value
}

func (c *Cache) Get(key string) (interface{}, bool) {
	c.RLock()
	defer c.RUnlock()
	value, exists := c.items[key]
	return value, exists
}

func main() {
	// SafeCounter example
	counter := NewSafeCounter()
	var wg sync.WaitGroup

	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < 10; j++ {
				counter.Increment(fmt.Sprintf("goroutine-%d", id))
			}
		}(i)
	}

	wg.Wait()

	fmt.Println("Counter values:")
	for k, v := range counter.GetAll() {
		fmt.Printf("%s: %d\n", k, v)
	}

	// Cache example
	cache := NewCache()

	cache.Set("name", "Alice")
	cache.Set("age", 30)

	if name, ok := cache.Get("name"); ok {
		fmt.Printf("\nCache name: %v\n", name)
	}
}
