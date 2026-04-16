// 2) Detect Memory Leak
// ✅ (A) Check memory using runtime.ReadMemStats()
// ❌ Memory leak example (global reference holds memory)

package main

import (
	"fmt"
	"runtime"
	"time"
)

func printMem() {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	fmt.Printf("HeapAlloc = %v MB\n", m.HeapAlloc/1024/1024)
}

var store [][]byte

func main() {
	for i := 0; i < 50; i++ {
		b := make([]byte, 10*1024*1024) // 10 MB

		//store = append(store, b)
		// ❌ referenced forever
		// Because store holds references, GC can’t free memory.
		// ✅ Pool helps only when buffers are temporary and returned back for reuse.

		// Fix 1. Best Solution
		// Don’t store buffers at all
		// ✅ use buffer
		// b[0] = byte(i)

		// Fix 2: If you must store, then CLEAR it properly
		// ✅ clear old data (example: keep only last 5)
		// store = append(store, b)
		// if len(store) > 5 {
		// 	store = store[len(store)-5:]
		// }

		printMem()
		time.Sleep(200 * time.Millisecond)
	}
}

// ✅ sync.Pool is for reuse optimization
// ✅ Actual memory leak fix = remove unwanted references

// ⭐ Important Note (must know)
// ✅ sync.Pool reduces allocations
// ❌ it does not guarantee memory stays low, because GC may clear pool anytime.
