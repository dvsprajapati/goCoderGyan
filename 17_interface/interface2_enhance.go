package main

import "fmt"

type PaymentGateway interface {
	Pay(amount float32) error
	Refund(amount float32, account string) error
}

type PaymentService struct {
	gateway PaymentGateway
}

func NewPaymentService(gateway PaymentGateway) *PaymentService {
	return &PaymentService{gateway: gateway}
}

func (ps *PaymentService) MakePayment(amount float32) error {
	fmt.Printf("Initiating payment of $%.2f\n", amount)
	return ps.gateway.Pay(amount)
}

func (ps *PaymentService) IssueRefund(amount float32, account string) error {
	fmt.Printf("Issuing refund of $%.2f to %s\n", amount, account)
	return ps.gateway.Refund(amount, account)
}

// RazorPay
type RazorPay struct{}

func (rp *RazorPay) Pay(amount float32) error {
	fmt.Printf("RazorPay: Processing payment of $%.2f\n", amount)
	return nil
}

func (rp *RazorPay) Refund(amount float32, account string) error {
	fmt.Printf("RazorPay: Refunding $%.2f to %s\n", amount, account)
	return nil
}

// Stripe
type Stripe struct{}

func (s *Stripe) Pay(amount float32) error {
	fmt.Printf("Stripe: Charging $%.2f\n", amount)
	return nil
}

func (s *Stripe) Refund(amount float32, account string) error {
	fmt.Printf("Stripe: Sending $%.2f to %s\n", amount, account)
	return nil
}

func main() {
	// Create services with different gateways
	razorpayService := NewPaymentService(&RazorPay{})
	stripeService := NewPaymentService(&Stripe{})

	// Use them interchangeably
	razorpayService.MakePayment(100.00)
	stripeService.MakePayment(200.00)

	// Switch gateway dynamically
	service := NewPaymentService(&RazorPay{})
	service.MakePayment(50.00)

	// Change to Stripe
	service.gateway = &Stripe{}
	service.MakePayment(75.00)
}
