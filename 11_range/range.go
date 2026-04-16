package main

import (
	"fmt"
)

// iterating over data structure.

func main() {
	// normal for loop
	// nums := []int{4, 5, 6} // this is slice
	// for i := 0; i < len(nums); i++ {
	// 	fmt.Println(nums[i])
	// }

	// same above code we can write using rang
	// nums := []int{4, 5, 6} // this is slice
	// sum := 0
	// for _, num := range nums {
	// 	sum = sum + num
	// }
	// fmt.Println("sum of:", sum)

	// // range used on map
	// personalDetails := map[string]string{"fname": "Divyesh", "lname": "Prajapati", "age": "38"}
	// for key, val := range personalDetails {
	// 	fmt.Println("key:", key, "Val:", val)
	// }

	// range used on string
	// here k value means starting byte of rune
	for k, v := range "golang" {
		fmt.Println("key:", k, "Val:", string(v))
	}

}
