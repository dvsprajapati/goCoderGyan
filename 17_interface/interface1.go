package main

import "fmt"

// using below example we can implment one payment Gateway what we have to do if another
// payment gateway come in feature like paypal,stripe
// here we make another struct and change in makePayment method which is not properway
// Here we are not follow open/closed solid principal
// also not able to do UNIT test on makePayment.
// below example what we facing problem. solution you can find in interface2.go file

// Key Points Summary:
// 1. Implicit Implementation - Types implement interfaces automatically
// 2. Duck Typing - "If it quacks like a duck, it's a duck"
// 3. Empty Interface - interface{} can hold any type
// 4. Method Sets - Determines what interfaces a type satisfies
// 5.Interface Composition - Combine smaller interfaces
// 6.Accept Interfaces, Return Structs - Common Go idiom
// 7.Type Assertion - Extract concrete type from interface
// 8.Type Switch - Handle multiple types in switch statement
// 9.Pointer vs Value Receivers - Affects interface satisfaction
// 10.Interface Guards - Compile-time checking with var _ Interface = (*Type)(nil)
// Interfaces are Go's primary mechanism for abstraction and polymorphism. They enable clean, testable, and decoupled code by focusing on behavior rather than implementation.

type payment struct {
	gateway razorpay
}

func (p payment) makePayment(amount float32) {
	// razorpayPaymentGw := razorpay{}
	// razorpayPaymentGw.pay(amount)

	// stripePaymentGw := stripe{}
	// stripePaymentGw.pay(amount)

	p.gateway.pay(amount)
}

type razorpay struct{}

func (r razorpay) pay(amount float32) {
	// logic to make payment
	fmt.Println("making payment using razorpay", amount)
}

type stripe struct{}

func (s stripe) pay(amount float32) {
	fmt.Println("Making payment using stripe", amount)
}

type fakePayment struct{}

func (f fakePayment) pay(amount float32) {
	fmt.Println("Making payment using fake Gateway for testin ", amount)
}

func main() {
	// stripePaymentGw := stripe{}
	razorpayPaymentGw := razorpay{}
	// fakePayment := fakePayment{}
	newPayment := payment{
		gateway: razorpayPaymentGw,
		// gateway: fakePayment, // if we do again we have to change in payment struct and which is tightly couple and we can nor test.
	}
	newPayment.makePayment(50)
}
