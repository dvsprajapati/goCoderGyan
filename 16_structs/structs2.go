package main

import (
	"fmt"
	"time"
)

// struct behave like class in go

type orderData struct {
	id        string
	amount    float32
	status    string
	createdAt time.Time // nano second precesion
}

// constructor in go
func newOrder(id string, amount float32, status string) *orderData {
	myOrderData := orderData{
		id:     id,
		amount: amount,
		status: status,
	}

	return &myOrderData
}

func main() {

	myOrderData := newOrder("1", 30.50, "Received")

	fmt.Println(myOrderData)
	fmt.Println(myOrderData.amount)

	// if need struct means for data assigned or manipulation only once then we can decalare like
	// looks like javascript literals

	// language:= struct{
	// 	name string
	// 	isGood bool
	// }{
	// 	name: "English",
	// 	isGood: true,
	// }

	language := struct {
		name   string
		isGood bool
	}{"English", true}

	fmt.Println(language)

}
