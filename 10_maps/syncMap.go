package main

// func main() {
	// m := make(map[int]int)
	// // This will cause RACE CONDITION or PANIC!
	// for i := 0; i < 10; i++ {
	// 	go func(i int) {
	// 		m[i] = i * 2 // Concurrent write - UNSAFE!
	// 	}(i)
	// }

	// time.Sleep(time.Second)
	// fmt.Println("This might panic with: fatal error: concurrent map writes")
// }

// Solution 1: Use sync.RWMutex (Most Common)

// func main() {
	// m := make(map[int]int)
	// var mu sync.RWMutex
	// var wg sync.WaitGroup

	// for i := 1; i <= 100; i++ {
	// 	wg.Add(1)
	// 	go func(i int) {
	// 		defer wg.Done()
	// 		mu.Lock()
	// 		m[i] = i * 2
	// 		mu.Unlock()
	// 	}(i)
	// }
	// wg.Wait()
	// fmt.Println("Map size:", m)
// }

// Solution 2: Use sync.Map (Built-in Concurrent Map)

// package main

// import (
//     "fmt"
//     "sync"
// )

// func main() {
//     var m sync.Map
//     var wg sync.WaitGroup

//     for i := 0; i < 100; i++ {
//         wg.Add(1)
//         go func(i int) {
//             defer wg.Done()
//             m.Store(i, i*2)
//         }(i)
//     }

//     wg.Wait()

//     // To read values
//     count := 0
//     m.Range(func(key, value interface{}) bool {
//         count++
//         return true
//     })
//     fmt.Println("Map size:", count)
// }

// Solution 4: Use sync.Mutex with WaitGroup

// package main

// import (
//     "fmt"
//     "sync"
// )

// func main() {
//     m := make(map[int]int)
//     var mu sync.Mutex
//     var wg sync.WaitGroup

//     for i := 0; i < 100; i++ {
//         wg.Add(1)
//         go func(i int) {
//             defer wg.Done()
//             mu.Lock()
//             defer mu.Unlock()
//             m[i] = i * 2
//         }(i)
//     }

//     wg.Wait()
//     fmt.Println("Map size:", len(m))
// }
