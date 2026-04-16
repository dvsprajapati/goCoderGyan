package main

import "fmt"

// Interfaces - structs implicitly implement interfaces

// Below example shown a perfect real-world use case of using an interface as a struct field.
// This is the Dependency Injection pattern in Go. Let me analyze and enhance your example:

type paymenter interface {
	pay(amount float32)
	refund(amount float32, account string)
}

type payment struct {
	gateway paymenter
}

func (p payment) makePayment(amount float32) {
	p.gateway.pay(amount)
}

type razorpay struct{}

func (r razorpay) pay(amount float32) {
	// logic to make payment
	fmt.Println("making payment using razorPay", amount)
}

func (r razorpay) refund(amount float32, account string) {
	fmt.Println("RazorPay refund amount", amount, account)
}

type stripe struct{}

func (s stripe) pay(amount float32) {
	// logic to make payment
	fmt.Println("making payment using stripe", amount)
}

func (s stripe) refund(amount float32, account string) {
	fmt.Println("Stripe refund amount", amount, account)
}

// type fakePayment struct{}

// func (f fakePayment) pay(amount float32) {
// 	fmt.Println("making payment using fake payment Gateway", amount)
// }

func main() {
	// razorpayPaymentGw := razorpay{}
	stripePaymentGw := stripe{}
	// fakePaymentGw := fakePayment{}
	newPayment := payment{
		// gateway: razorpayPaymentGw,
		gateway: stripePaymentGw,
		// gateway: fakePaymentGw,
	}
	newPayment.gateway.pay(500)
}
