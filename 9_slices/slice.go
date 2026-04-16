package main

import (
	"fmt"
	"sort"
)

// slice means its dynamic array. its expand automatically
// most used in go with useful method

// 1. var num = []int{}
// 	Creates a slice literal with zero length and capacity
// 	Memory is allocated for the slice header
// 	This is not nil - it's an empty slice
// 	len(num) = 0, cap(num) = 0

// 2. var num = make([]int, 0)
// 	Uses make() to create a slice with length 0 and unspecified capacity
// 	This is also not nil - it's an empty slice
// 	len(num) = 0, cap(num) = 0 (default)
// 	You could specify capacity: make([]int, 0, 10) would create capacity 10

// 3. var nums []int
// 	Declares a nil slice
// 	No memory is allocated for the underlying array
// 	The slice pointer is nil
// 	len(nums) = 0, cap(nums) = 0
// 	It's the zero value for slices

func main() {
	// unintilize  slice has nil value
	// var nums []int
	// fmt.Println(nums == nil)
	// fmt.Println(len(nums))
	// fmt.Println("Capcity check:", cap(nums))
	// fmt.Println("Length check:", len(nums))

	// var numValue = make([]int, 3)
	// // fmt.Println(numValue)
	// // fmt.Println(numValue == nil)
	// // Capacity => Maximum number of elements can fit
	// numValue[0] = 5
	// fmt.Println(numValue)
	// fmt.Println("Capcity before:", cap(numValue))
	// fmt.Println("Length before:", len(numValue))

	// numValue = append(numValue, 1)
	// numValue = append(numValue, 2)
	// numValue = append(numValue, 3)
	// fmt.Println(numValue)
	// fmt.Println("Capcity after:", cap(numValue))
	// fmt.Println("Length after:", len(numValue))

	// var num = []int{}
	// fmt.Println(num)
	// fmt.Println("Capcity :", cap(num))
	// fmt.Println("Length :", len(num))
	// num = append(num, 1)
	// num = append(num, 2)
	// fmt.Println("Capcity :", cap(num))
	// fmt.Println("Length :", len(num))

	// var numcopy = make([]int, 0, 5)
	// numcopy = append(numcopy, 2)
	// var numcopy2 = make([]int, len(numcopy))

	// //copy function
	// copy(numcopy2, numcopy)
	// fmt.Println(numcopy, numcopy2)

	//slice operator
	// var nums = []int{1, 2, 3}
	// fmt.Println(nums[1:])

	// slices package

	// var nums1 = []int{1, 2}
	// var nums2 = []int{1, 2,3}

	// fmt.Println(slices.Equal(nums1, nums2))
	// fmt.Println(slices.Clone(nums1))

	// var nums = [][]int{{1, 2, 3}, {4, 5, 6}}
	// fmt.Println(nums)

	s1 := []int{7, 5, 1, 2, 8}

	sort.Ints(s1)   // sort perform on string, float
	fmt.Println(s1) // [1,2,5,7,8]

	fmt.Println(sort.SearchInts(s1, 5)) // return index 2

	s2 := []int{4, 8, 9, 10, 11}
	updateSlice := deletefromSlice(s2, 2)
	fmt.Println(updateSlice)

	// Example
	s3 := []int{1, 2, 3, 4, 5}
	s3 = deleteElement(s, 2)  // [1, 2, 4, 5]
	s3 = deleteRange(s, 1, 3) // [1, 5]
	s3 = deleteFast(s, 0)     // [5]

}

func deletefromSlice(s2 []int, index int) []int {
	return append(s2[:index], s2[index+1:]...)
}

func appendSlice(s2 []int, arr ...int) []int {
	return append(s2, arr...)
}

// Delete single element at index i
func deleteElement(s []int, i int) []int {
	return append(s[:i], s[i+1:]...)
}

// Delete range [i:j]
func deleteRange(s []int, i, j int) []int {
	return append(s[:i], s[j:]...)
}

// Delete without preserving order (faster)
func deleteFast(s []int, i int) []int {
	s[i] = s[len(s)-1] // Replace with last element
	return s[:len(s)-1]
}
