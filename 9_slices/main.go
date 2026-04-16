package main

import "fmt"

func main() {
	// A1 = {1,2,3,4,5} 5 5

	sliceA := []int{1, 2, 3, 4, 5}
	fmt.Printf("Address of sliceA %p\n", sliceA)        // [ptr to A, 5, 5]
	fmt.Printf("address of sliceA[0] %p\n", &sliceA[0]) // Address of sliceA 0xc00001c240
	fmt.Printf("address of sliceA[1] %p\n", &sliceA[1])
	fmt.Printf("address of sliceA[2] %p\n", &sliceA[2])
	fmt.Printf("address of sliceA[3] %p\n", &sliceA[3])
	fmt.Printf("address of sliceA[4] %p\n", &sliceA[4])
	fmt.Println(sliceA, len(sliceA), cap(sliceA))

	sliceB := sliceA[:3]                         //  [ptr to A,3,5]
	fmt.Printf("Address of sliceB %p\n", sliceB) // Address of sliceB 0xc00001c240
	fmt.Printf("address of sliceB[0] %p\n", &sliceB[0])
	fmt.Printf("address of sliceB[1] %p\n", &sliceB[1])
	fmt.Printf("address of sliceB[2] %p\n", &sliceB[2])
	fmt.Println(sliceB, len(sliceB), cap(sliceB))

	// Memory Reallocation
	// => when capacity exceeded:
	//     -> New array is allocated
	//     -> elements are copied
	//     -> old array becomes eligible for GC (Grabage collector)

	// A1 = [1 2 3 6 7 8] 6 10
	sliceB = append(sliceB, 6, 7, 8)                          //  [ptr to A1,6,10]
	fmt.Printf("Address of sliceB after append %p\n", sliceB) // Address of sliceB 0xc0000180a0 which is changed
	fmt.Printf("address of sliceB[0] %p\n", &sliceB[0])
	fmt.Printf("address of sliceB[1] %p\n", &sliceB[1])
	fmt.Printf("address of sliceB[2] %p\n", &sliceB[2])
	fmt.Printf("address of sliceB[3] %p\n", &sliceB[3])
	fmt.Printf("address of sliceB[4] %p\n", &sliceB[4])
	fmt.Println(sliceB, len(sliceB), cap(sliceB))

}
