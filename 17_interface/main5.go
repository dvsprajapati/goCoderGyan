package main

import "fmt"

// Interface defines what a payment gateway can do
type paymenter interface {
	pay(amount float32)
	refund(amount float32, account string)
}

// Payment struct with interface field - COMPOSITION
type PaymentProcessor struct {
	gateway paymenter
}

// Constructor function - dependency injection
func NewPaymentProcessor(gateway paymenter) *PaymentProcessor {
	return &PaymentProcessor{gateway: gateway}
}

// Business logic uses interface
func (p *PaymentProcessor) ProcessPayment(amount float32) error {
	fmt.Printf("Processing payment of $%.2f...\n", amount)
	p.gateway.pay(amount)
	fmt.Println("Payment processed successfully!")
	return nil
}

func (p *PaymentProcessor) ProcessRefund(amount float32, account string) error {
	fmt.Printf("Processing refund of $%.2f to %s...\n", amount, account)
	p.gateway.refund(amount, account)
	fmt.Println("Refund processed successfully!")
	return nil
}

// ========== CONCRETE IMPLEMENTATIONS ==========

// RazorPay implementation
type RazorPay struct {
	apiKey string
}

func NewRazorPay(apiKey string) *RazorPay {
	return &RazorPay{apiKey: apiKey}
}

func (r *RazorPay) pay(amount float32) {
	fmt.Printf("[RazorPay] Charging $%.2f using API Key: %s\n", amount, r.apiKey)
	// Actual API call would go here
}

func (r *RazorPay) refund(amount float32, account string) {
	fmt.Printf("[RazorPay] Refunding $%.2f to account: %s\n", amount, account)
}

// Stripe implementation
type Stripe struct {
	secretKey string
}

func NewStripe(secretKey string) *Stripe {
	return &Stripe{secretKey: secretKey}
}

func (s *Stripe) pay(amount float32) {
	fmt.Printf("[Stripe] Charging $%.2f using Secret Key: %s\n", amount, s.secretKey)
	// Actual Stripe API call
}

func (s *Stripe) refund(amount float32, account string) {
	fmt.Printf("[Stripe] Refunding $%.2f to account: %s\n", amount, account)
}

// ========== TESTING IMPLEMENTATION ==========

// Mock/Fake implementation for testing
type MockPaymentGateway struct {
	Payments []float32
	Refunds  []string
}

func NewMockPaymentGateway() *MockPaymentGateway {
	return &MockPaymentGateway{
		Payments: []float32{},
		Refunds:  []string{},
	}
}

func (m *MockPaymentGateway) pay(amount float32) {
	m.Payments = append(m.Payments, amount)
	fmt.Printf("[Mock] Payment recorded: $%.2f\n", amount)
}

func (m *MockPaymentGateway) refund(amount float32, account string) {
	record := fmt.Sprintf("$%.2f to %s", amount, account)
	m.Refunds = append(m.Refunds, record)
	fmt.Printf("[Mock] Refund recorded: %s\n", record)
}

// ========== MAIN ==========

func main() {
	fmt.Println("=== Payment Processing System ===\n")

	// 1. Using Stripe
	fmt.Println("1. Using Stripe Gateway:")
	stripe := NewStripe("sk_live_123456")
	processor1 := NewPaymentProcessor(stripe)
	processor1.ProcessPayment(99.99)
	processor1.ProcessRefund(25.00, "acc_123")

	fmt.Println("\n2. Using RazorPay Gateway:")
	// 2. Using RazorPay
	razorpay := NewRazorPay("rzp_live_789012")
	processor2 := NewPaymentProcessor(razorpay)
	processor2.ProcessPayment(149.99)

	fmt.Println("\n3. Using Mock Gateway (Testing):")
	// 3. Using Mock for testing
	mock := NewMockPaymentGateway()
	processor3 := NewPaymentProcessor(mock)
	processor3.ProcessPayment(50.00)
	processor3.ProcessRefund(10.00, "test_acc")

	fmt.Printf("\nMock recorded %d payments and %d refunds\n",
		len(mock.Payments), len(mock.Refunds))

	fmt.Println("\n4. Runtime switching of gateways:")
	// 4. Dynamic switching
	processor := NewPaymentProcessor(stripe)
	processor.ProcessPayment(200.00)

	// Switch gateway at runtime
	processor.gateway = razorpay
	processor.ProcessPayment(300.00)

	// Switch to mock
	processor.gateway = mock
	processor.ProcessPayment(400.00)
}

// ┌─────────────────────────────────────────────────────────┐
// │                    PaymentProcessor                     │
// │                                                         │
// │  ┌─────────────────────────────────────────────────┐    │
// │  │       gateway: paymenter (interface field)      │    │
// │  │                                                 │    │
// │  │  Can point to ANY implementation:               │    │
// │  │  • RazorPay                                     │    │
// │  │  • Stripe                                       │    │
// │  │  • MockPaymentGateway                           │    │
// │  │  • Any other that implements paymenter          │    │
// │  └─────────────────────────────────────────────────┘    │
// │                                                         │
// │  + ProcessPayment(amount)                               │
// │  + ProcessRefund(amount, account)                       │
// └─────────────────────────────────────────────────────────┘
//         │              │              │
//         │              │              │
//         ▼              ▼              ▼
// ┌──────────────┐ ┌──────────────┐ ┌──────────────────┐
// │   RazorPay   │ │    Stripe    │ │   MockPayment    │
// │              │ │              │ │                  │
// │  • pay()     │ │  • pay()     │ │  • pay()         │
// │  • refund()  │ │  • refund()  │ │  • refund()      │
// │              │ │              │ │  • Records calls │
// └──────────────┘ └──────────────┘ └──────────────────┘

// Summary
// Your example is excellent because it shows:

// Interface as struct field enables dependency injection

// Business logic is separated from implementation details

// Easy to test with mock implementations

// Flexible to add new payment gateways

// Follows Go idioms - accept interfaces, return structs
