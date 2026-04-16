package main

import (
	"fmt"
	"time"
)

// 1. Database Repository Pattern
type User struct {
	ID   int
	Name string
}

type UserRepository interface {
	FindByID(id int) (*User, error)
	Save(user *User) error
	Delete(id int) error
}

// 2. HTTP Handler Interface
type Handler interface {
	ServeHTTP(ResponseWriter, *Request)
}

type ResponseWriter interface {
	Write([]byte) (int, error)
	WriteHeader(statusCode int)
}

// 3. Logger Interface
type Logger interface {
	Debug(msg string, args ...interface{})
	Info(msg string, args ...interface{})
	Error(msg string, args ...interface{})
	WithFields(fields map[string]interface{}) Logger
}

// Console Logger implementation
type ConsoleLogger struct {
	level  string
	fields map[string]interface{}
}

func (cl *ConsoleLogger) Debug(msg string, args ...interface{}) {
	if cl.level == "debug" {
		fmt.Printf("[DEBUG] "+msg+"\n", args...)
	}
}

func (cl *ConsoleLogger) Info(msg string, args ...interface{}) {
	fmt.Printf("[INFO] "+msg+"\n", args...)
}

func (cl *ConsoleLogger) Error(msg string, args ...interface{}) {
	fmt.Printf("[ERROR] "+msg+"\n", args...)
}

func (cl *ConsoleLogger) WithFields(fields map[string]interface{}) Logger {
	newFields := make(map[string]interface{})
	for k, v := range cl.fields {
		newFields[k] = v
	}
	for k, v := range fields {
		newFields[k] = v
	}
	return &ConsoleLogger{
		level:  cl.level,
		fields: newFields,
	}
}

// 4. Payment Processor Interface
type PaymentMethod interface {
	Process(amount float64) (string, error)
	Validate() error
	GetType() string
}

type CreditCard struct {
	Number     string
	Expiry     string
	CVV        string
	CardHolder string
}

func (cc *CreditCard) Process(amount float64) (string, error) {
	// Process credit card payment
	return fmt.Sprintf("CC-%s-%.2f", cc.Number[len(cc.Number)-4:], amount), nil
}

func (cc *CreditCard) Validate() error {
	// Validate credit card
	if len(cc.Number) != 16 {
		return fmt.Errorf("invalid card number")
	}
	return nil
}

func (cc *CreditCard) GetType() string {
	return "credit_card"
}

type PayPal struct {
	Email string
}

func (pp *PayPal) Process(amount float64) (string, error) {
	// Process PayPal payment
	return fmt.Sprintf("PP-%s-%.2f", pp.Email, amount), nil
}

func (pp *PayPal) Validate() error {
	// Validate PayPal
	if pp.Email == "" {
		return fmt.Errorf("email required")
	}
	return nil
}

func (pp *PayPal) GetType() string {
	return "paypal"
}

type PaymentProcessor struct {
	methods map[string]PaymentMethod
}

func (pp *PaymentProcessor) RegisterMethod(method PaymentMethod) {
	pp.methods[method.GetType()] = method
}

func (pp *PaymentProcessor) ProcessPayment(methodType string, amount float64) (string, error) {
	method, exists := pp.methods[methodType]
	if !exists {
		return "", fmt.Errorf("payment method not supported")
	}

	if err := method.Validate(); err != nil {
		return "", err
	}

	return method.Process(amount)
}

func main() {
	// Logger example
	logger := &ConsoleLogger{level: "debug"}
	logger.Info("Application started")
	logger.WithFields(map[string]interface{}{
		"user_id": 123,
		"time":    time.Now(),
	}).Debug("User logged in")

	// Payment processor example
	processor := &PaymentProcessor{
		methods: make(map[string]PaymentMethod),
	}

	cc := &CreditCard{
		Number:     "4111111111111111",
		Expiry:     "12/25",
		CVV:        "123",
		CardHolder: "John Doe",
	}

	pp := &PayPal{Email: "john@example.com"}

	processor.RegisterMethod(cc)
	processor.RegisterMethod(pp)

	// Process payments
	transactionID, err := processor.ProcessPayment("credit_card", 99.99)
	if err != nil {
		fmt.Println("Credit card error:", err)
	} else {
		fmt.Println("Credit card transaction:", transactionID)
	}

	transactionID, err = processor.ProcessPayment("paypal", 49.99)
	if err != nil {
		fmt.Println("PayPal error:", err)
	} else {
		fmt.Println("PayPal transaction:", transactionID)
	}
}
