package main

import (
	"fmt"
	"sync"
	"time"
)

// RWMutex (Read/Write Lock)

type Config struct {
	data map[string]string
	mu   sync.RWMutex // Read/Write mutex
}

func NewConfig() *Config {
	return &Config{
		data: make(map[string]string),
	}
}

func (c *Config) Set(key, value string) {
	c.mu.Lock() // Write lock (exclusive)
	defer c.mu.Unlock()

	c.data[key] = value
	fmt.Printf("Set %s = %s\n", key, value)
}

func (c *Config) Get(key string) (string, bool) {
	c.mu.RLock() // Read lock (shared)
	defer c.mu.RUnlock()

	value, exists := c.data[key]
	return value, exists
}

func (c *Config) GetAll() map[string]string {
	c.mu.RLock()
	defer c.mu.RUnlock()

	// Create a copy to avoid data races
	result := make(map[string]string)
	for k, v := range c.data {
		result[k] = v
	}
	return result
}

func main() {
	config := NewConfig()
	var wg sync.WaitGroup

	// Writer goroutines (less frequent)
	for i := 0; i < 3; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			fmt.Sprintf("key%d", id)
			config.Set(fmt.Sprintf("key%d", id), fmt.Sprintf("value%d", id))
			time.Sleep(10 * time.Millisecond) // Simulate work
		}(i)
	}

	// Reader goroutines (more frequent)
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < 3; j++ {
				key := fmt.Sprintf("key%d", j%3)
				value, exists := config.Get(key)
				if exists {
					fmt.Printf("Reader %d: Got %s = %s\n", id, key, value)
				}
				time.Sleep(5 * time.Millisecond)
			}
		}(i)
	}

	wg.Wait()

	fmt.Println("\nFinal config:")
	for k, v := range config.GetAll() {
		fmt.Printf("%s: %s\n", k, v)
	}
}
