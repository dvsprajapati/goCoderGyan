package main

import "fmt"

// generics introduced in 1.18 version

// Key Points Summary:
// 1.Type Parameters - [T any] declares a generic type
// 2.Constraints - Use interface{} with type sets or built-in constraints
// 3.Type Inference - Compiler can often infer types from arguments
// 4.Comparable - Built-in constraint for == and != operations
// 5.~ Operator - Type approximation (e.g., ~int matches int and type MyInt int)
// 6.No Generic Methods - Only types and functions can be generic
// 7.Performance - Generics are compile-time, no runtime overhead
// 8.Best Use Cases - Data structures, algorithms, utility functions

// func printIntSlice(items []int) {
// 	for _, val := range items {
// 		fmt.Println(val)
// 	}
// }

// func printStringSlice(items []string) {
// 	for _, val := range items {
// 		fmt.Println(val)
// 	}
// }

// instead of implment individual function, need to implment for any type which prevent duplicate code and which follow Do not repeat yorself
func printSlice[T any](items []T) {
	// func printSlice[T comparable](items []T) { //also we can used comparable instead of define multiple data type. comparable cover all kind of data type
	// func printSlice[T int | string](items []T) { //if we allow spectifc data type instead of any then used |
	// func printSlice[T interface{}](items []T)  { //we can used interface instead of any
	// func printSlice[T interface{}](items []T)  { //we can used interface instead of any
	for _, val := range items {
		fmt.Println(val)
	}
}

func main() {

	nums := []int{1, 2, 3, 4, 5}
	// printIntSlice(nums)

	//lang := []string{"go", "php", "Java", "C#"}
	// printStringSlice(lang)

	printSlice(nums)

}
