package main

// func main() {
// 	messageChan := make(chan string)
// 	messageChan <- "Divyesh"
// 	msg := <-messageChan
// 	fmt.Println(msg)
// }

// sending data
// func processNum(numChan chan int) {
// 	for num := range numChan {
// 		fmt.Println("Processing:", num)
// 		time.Sleep(time.Second * 1)
// 	}
// }

// Received Data
// func sumNumber(result chan int, num1 int, num2 int) {
// 	sumTotal := num1 + num2
// 	result <- sumTotal
// }

func main() {
	// numChan := make(chan int)
	// go processNum(numChan)

	// for {
	// 	numChan <- rand.Intn(100)
	// }
	// numChan <- 5

	// time.Sleep(time.Second * 1)

	/* //
	result := make(chan int)
	go sumNumber(result, 5, 4)
	output := <-result  // blocking
	fmt.Println("Output:", output)
	*/
}
