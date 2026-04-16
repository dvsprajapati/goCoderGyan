package main

import (
	"fmt"
	"time"
)

// order struct
// if you don't set any field, default value is zero value
// means if int =>0 , string=>"", float =>0, bool => false
type orderInfo struct {
	id        string
	amount    float32
	status    string
	createdAt time.Time // nano second precesion
}

// receiver type
func (o *orderInfo) changeStatus(status string) {
	o.status = status
}

func (o *orderInfo) getAmount() float32 {
	return o.amount
}

func main() {

	myOrder := orderInfo{
		id:     "ABC1",
		amount: 50.65,
		status: "Active",
	}
	myOrder.createdAt = time.Now()

	myOrder.changeStatus("Delivered")
	fmt.Println("My Order struct", myOrder)

	fmt.Println("Get Amount", myOrder.getAmount())

}
