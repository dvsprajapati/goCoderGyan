package main

import "fmt"

func main() {
	// Works with all types!
	fmt.Println(Sum(10, 20))           // 30 (int)
	fmt.Println(Sum(3.14, 2.71))       // 5.85 (float64)
	fmt.Println(Sum("Hello", "World")) // "HelloWorld" (string)

}

// ✅ With generics - single function
func Sum[T int | float64 | string](a, b T) T {
	return a + b
}

// // ❌ Without generics - duplicate code
// func SumInts(a, b int) int {
//     return a + b
// }

// func SumFloats(a, b float64) float64 {
//     return a + b
// }

// func SumStrings(a, b string) string {
//     return a + b
// }

// // Need separate functions for each type!
