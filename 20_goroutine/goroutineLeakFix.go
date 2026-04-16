// Detect Goroutine Leak
// (A) Quick check using runtime.NumGoroutine()
// ❌ Goroutine leak example

// package main

// import (
// 	"fmt"
// 	"runtime"
// 	"time"
// )

// func main() {
// 	ch := make(chan int)

// 	for i := 0; i < 1000; i++ {
// 		go func() {
// 			<-ch // ❌ waiting forever (no sender)
// 		}()
// 	}

// 	time.Sleep(1 * time.Second)
// 	fmt.Println("Goroutines:", runtime.NumGoroutine())
// }

// ✅ Output will be high like: Goroutines: 1001 Meaning: goroutines are stuck → leak.

package main

import (
	"context"
	"fmt"
	"runtime"
	"time"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())

	for i := 0; i < 1000; i++ {
		go func() {
			for {
				select {
				case <-ctx.Done():
					return // ✅ exit properly
				default:
					time.Sleep(10 * time.Millisecond)
				}
			}
		}()
	}

	time.Sleep(1 * time.Second)
	cancel() // ✅ stop all goroutines
	time.Sleep(500 * time.Millisecond)
	fmt.Println("Goroutines:", runtime.NumGoroutine())
}
