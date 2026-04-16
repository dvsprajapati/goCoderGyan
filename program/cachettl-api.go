// Goroutine-safe cache  with TTL
// Problem without caching - High DB laod, Latency Increase,Poor Scalablity, High Infra cost
// if multiple go routine try to read value from cache then race condition arise.
// sync.Mutex synchronize shared resource between multiple go routine.(When writes are frequent or critical sections are very short)
// sync.RWMutex -- Multiple Readers at the same time,only one writer and no readers during writer (When reads are much more frequent than writes (90%+ reads))

// var mu sync.RWMutex
// mu.RLock() // Reader lock
// mu.RUnlock() // Reader unlock
// mu.Lock() // writer lock which hold only one go routine.
// mu.Unlock() // unlock writer

package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"
)

type Cache struct {
	mu   sync.RWMutex
	data map[string]Item
}

type Item struct {
	value      string
	expiration int64
}

func NewCache() *Cache {
	return &Cache{
		data: make(map[string]Item),
	}
}

// only one Writer Allowed
func (c *Cache) Set(key string, value string, ttl time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.data[key] = Item{
		value:      value,
		expiration: time.Now().Add(ttl).Unix(),
	}
}

func (c *Cache) get(key string) (string, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	item, ok := c.data[key]
	if !ok {
		return "", false
	}
	if item.expiration < time.Now().Unix() {
		return "", false
	}
	return item.value, true

}

func (c *Cache) Delete(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	delete(c.data, key)
}

var cache = NewCache()

// ---------- Request ----------
type SetRequest struct {
	Key   string `json:"key"`
	Value string `json:"value"`
	TTL   int    `json:"ttl"` // seconds
}

// ---------- POST /set ----------
func setHandler(w http.ResponseWriter, r *http.Request) {

	var req SetRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json", 400)
		return
	}

	cache.Set(req.Key, req.Value, time.Duration(req.TTL)*time.Second)

	w.Write([]byte("stored"))
}

// ---------- GET /get?key=abc ----------
func getHandler(w http.ResponseWriter, r *http.Request) {

	key := r.URL.Query().Get("key")

	val, ok := cache.get(key)

	if !ok {
		http.Error(w, "not found", 404)
		return
	}

	w.Write([]byte(val))
}

// ---------- DELETE /delete?key=abc ----------
func deleteHandler(w http.ResponseWriter, r *http.Request) {

	key := r.URL.Query().Get("key")

	cache.Delete(key)

	w.Write([]byte("deleted"))
}

func main() {

	// existing test
	cache.Set("Go1", "Divyesh", 2*time.Second)

	val, found := cache.get("Go1")
	fmt.Println(val, found)

	time.Sleep(time.Second * 3)

	val1, found1 := cache.get("Go1")
	fmt.Println(val1, found1)

	// -------- API --------

	mux := http.NewServeMux()
	mux.HandleFunc("POST /set", setHandler)
	mux.HandleFunc("GET /get", getHandler)
	mux.HandleFunc("DELETE /delete", deleteHandler)

	fmt.Println("Server started at :8080")

	http.ListenAndServe(":8080", mux)
}
