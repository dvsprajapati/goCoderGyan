package main

import (
	"fmt"
	"time"
)

func task(i int) {
	fmt.Println(i)
}

func main() {
	// fmt.Println("TimeStart", time.Since(time.Now()))
	for i := 0; i <= 10; i++ {
		go task(i)

		// anonymas function
		// go func(i int) {
		// 	fmt.Println(i)
		// }(i)
	}

	time.Sleep(2 * time.Second)
}
