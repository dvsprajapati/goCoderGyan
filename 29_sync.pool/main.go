// Sync.Pool Definition
// sync.Pool is a Go concurrency-safe object pool that temporarily stores allocated objects for reuse, reducing garbage collection pressure and improving performance by recycling objects instead of constantly allocating new ones.
// https://www.youtube.com/results?search_query=sync.pool+golang

// Key Characteristics
// 1. Thread-safe - Can be used concurrently by multiple goroutines
// 2. Automatic cleanup - Pooled objects may be garbage collected
// 3. No size limit - Pool grows and shrinks based on demand
// 4. Temporary storage - Objects are cleared between GC cycles

package main

import (
	"fmt"
	"sync"
	"time"
)

type SomeObject struct {
	Data [1024 * 1024]byte
}

var memorySize int

func CreateObject() *SomeObject {
	memorySize++ // count allocations
	return &SomeObject{}
}

// with out sync.pool and see memorySize
// func main() {
// 	var Objects []*SomeObject

// 	// create large number of objects WITHOUT reuse
// 	for i := 0; i < 1000; i++ {
// 		obj := CreateObject()
// 		Objects = append(Objects, obj) // keep reference so GC can't free
// 	}
// 	// simulate work
// 	time.Sleep(2 * time.Second)
// 	fmt.Println("Allocated objects:", memorySize)
// 	fmt.Println("Done")
// }

// // with sync.pool and see memorySize
func main() {
	var memorySize int
	objectPool := sync.Pool{
		New: func() any {
			memorySize++
			return CreateObject()
		},
	}
	for i := 0; i < 1000; i++ {
		obj := objectPool.Get().(*SomeObject)
		// use object
		obj.Data[0] = 1
		objectPool.Put(obj)
	}
	time.Sleep(2 * time.Second)
	fmt.Println("New() called:", memorySize)
}

// ⭐ Conclusion line

// ✅ Without pool: every loop creates new object → allocations = 1000
// ✅ With pool: reuse objects → allocations become very less

// with sync.pool, go routine and see memorySize

// func main() {
// 	var memorySize int
// 	var wg sync.WaitGroup
// 	objectPool := sync.Pool{
// 		New: func() any {
// 			memorySize++
// 			return CreateObject()
// 		},
// 	}
// 	for i := 0; i < 1000; i++ {
// 		wg.Add(1)
// 		go func() {
// 			defer wg.Done()
// 			obj := objectPool.Get().(*SomeObject)
// 			// use object
// 			obj.Data[0] = 1
// 			objectPool.Put(obj)
// 		}()
// 	}
// 	wg.Wait()
// 	// time.Sleep(2 * time.Second)
// 	fmt.Println("New() called:", memorySize)
// }
