package main

import (
	"fmt"
	"time"
)

// order struct
type order struct {
	id        string
	amount    float32
	status    string
	createdAt time.Time // nano second precesion
}

func main() {

	myorder := order{
		id:     "ABC1",
		amount: 50.65,
		status: "Active",
	}
	myorder.createdAt = time.Now()
	fmt.Println("My Order struct", myorder)

	fmt.Println(myorder.status)

	myOrder2 := order{
		id:        "2",
		amount:    100,
		status:    "Deliverd",
		createdAt: time.Now(),
	}
	myorder.status = "Paid"

	fmt.Println("My Order struct2", myOrder2)
	fmt.Println("My Order struct2", myorder)
}
