package main

import "fmt"

func main() {
	num := 1
	// changeNum(num)
	// fmt.Println("after change in main num", num)

	fmt.Println("num Memory Value", num)
	fmt.Println("num Memory Addresss", &num)
	changeNumRef(&num)
	fmt.Println("after change in main num", num)

}

// // by value
// func changeNum(num int) {
// 	num = 5
// 	fmt.Println("in change num", num)
// }

// by refernece

func changeNumRef(num *int) {
	*num = 5
	fmt.Println("in change num ref", num)
	fmt.Println("in change num ref Value", *num)
}
