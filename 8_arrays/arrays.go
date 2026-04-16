package main

import "fmt"

// numbers sequence of specific length
// used array when you predict fixed length array using that you can optimized array.
// if you don't know about length then used slice.
func main() {

	// when we intialize default value 0 add for integer
	var nums [6]int

	// get array length
	// fmt.Println(len(nums))

	nums[0] = 5
	fmt.Println(nums)
	fmt.Println(nums[0])

	var boolval [3]bool
	fmt.Println(boolval)

	var strvalue [4]string
	fmt.Println(strvalue)
	strvalue[0] = "divyesh"
	fmt.Println(strvalue)

	// decalred array & assigned value in single line
	numsAssign := [3]int{1, 2, 3}
	fmt.Println(numsAssign)

	// 2D array
	numsTwoDimArr := [2][2]int{{1, 2}, {3, 4}}
	fmt.Println(numsTwoDimArr)

	numsArr := [...]int{1, 2, 3, 4, 5}
	fmt.Println(numsArr)
	fmt.Println("Length:", len(numsArr))

}
