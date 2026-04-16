package main

// Go program that prints numbers from 1 to 10 in order using two goroutines (one for odd numbers, one for even numbers) synchronized with channels.

// func main() {
// 	oddCh := make(chan bool)
// 	evenCh := make(chan bool)
// 	doneCh := make(chan bool)

// 	// odd go routine
// 	go func() {
// 		for i := 1; i < 10; i += 2 {
// 			<-oddCh
// 			fmt.Println(i)
// 			evenCh <- true
// 		}
// 	}()

// 	go func() {
// 		for i := 2; i <= 10; i += 2 {
// 			<-evenCh
// 			fmt.Println(i)
// 			if i == 10 {
// 				doneCh <- true
// 				return
// 			}
// 			oddCh <- true
// 		}

// 	}()
// 	oddCh <- true
// 	<-doneCh
// }

// Using Wait group

// func main() {
// 	oddCh := make(chan bool)
// 	evenCh := make(chan bool)

// 	var wg sync.WaitGroup
// 	wg.Add(2)
// 	// odd go routine
// 	go func() {
// 		defer wg.Done()
// 		for i := 1; i < 10; i += 2 {
// 			<-oddCh
// 			fmt.Println(i)
// 			evenCh <- true
// 		}
// 	}()

// 	go func() {
// 		defer wg.Done()
// 		for i := 2; i <= 10; i += 2 {
// 			<-evenCh
// 			fmt.Println(i)
// 			if i < 10 {
// 				oddCh <- true
// 			}
// 		}
// 	}()
// 	oddCh <- true
// 	wg.Wait()
// }

/**************** ODD/ EVEN using Slice array *************/


// func main() {
// 	arrInput := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
// 	oddCh := make(chan int)
// 	ExenCh := make(chan int)

// 	go func() {
// 		for _, i := range arrInput {
// 			if i%2 != 0 {
// 				oddCh <- i
// 			}
// 		}
// 		close(oddCh)
// 	}()

// 	go func() {
// 		for _, i := range arrInput {
// 			if i%2 == 0 {
// 				ExenCh <- i
// 			}
// 		}
// 		close(ExenCh)
// 	}()

// 	var odd []int
// 	for v := range oddCh {
// 		odd = append(odd, v)
// 	}

// 	var even []int
// 	for v := range ExenCh {
// 		even = append(even, v)
// 	}

// 	fmt.Println("Odd:", odd)
// 	fmt.Println("Even:", even)
// }

/**************** ODD/ EVEN with wait group *************//


func main() {
	arrInput := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	oddCh := make(chan int)
	evenCh := make(chan int)

	var wg sync.WaitGroup
	wg.Add(2)

	var oddArray []int
	var evenArray []int

	// Start receivers first
	go func() {
		defer wg.Done()
		for i := range oddCh {
			oddArray = append(oddArray, i)
		}
	}()

	go func() {
		defer wg.Done()
		for i := range evenCh {
			evenArray = append(evenArray, i)
		}
	}()

	// Sender
	go func() {
		for _, i := range arrInput {
			if i%2 == 0 {
				evenCh <- i
			} else {
				oddCh <- i
			}
		}
		close(oddCh)
		close(evenCh)
	}()

	// Wait for receivers to finish
	wg.Wait()

	fmt.Println("Odd:", oddArray)
	fmt.Println("Even:", evenArray)
}