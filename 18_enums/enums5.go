package main

import (
	"encoding/json"
	"fmt"
	"strings"
)

// Enum with JSON Marshaling/Unmarshaling

// 9. Enum with JSON support
type OrderStatus int

const (
	StatusPending OrderStatus = iota
	StatusProcessing
	StatusShipped
	StatusDelivered
	StatusCancelled
)

func (s OrderStatus) String() string {
	return [...]string{
		"pending",
		"processing",
		"shipped",
		"delivered",
		"cancelled",
	}[s]
}

// Marshal to JSON string
func (s OrderStatus) MarshalJSON() ([]byte, error) {
	return json.Marshal(s.String())
}

// Unmarshal from JSON string
func (s *OrderStatus) UnmarshalJSON(data []byte) error {
	var str string
	if err := json.Unmarshal(data, &str); err != nil {
		return err
	}

	switch strings.ToLower(str) {
	case "pending":
		*s = StatusPending
	case "processing":
		*s = StatusProcessing
	case "shipped":
		*s = StatusShipped
	case "delivered":
		*s = StatusDelivered
	case "cancelled":
		*s = StatusCancelled
	default:
		return fmt.Errorf("invalid order status: %s", str)
	}
	return nil
}

// Order with enum field
type Order struct {
	ID     int         `json:"id"`
	Status OrderStatus `json:"status"`
	Amount float64     `json:"amount"`
}

func main() {
	// Create order
	order := Order{
		ID:     12345,
		Status: StatusProcessing,
		Amount: 99.99,
	}

	// Marshal to JSON
	jsonData, err := json.MarshalIndent(order, "", "  ")
	if err != nil {
		panic(err)
	}

	fmt.Println("Order as JSON:")
	fmt.Println(string(jsonData))

	// Unmarshal from JSON
	jsonStr := `{
        "id": 67890,
        "status": "shipped",
        "amount": 149.99
    }`

	var newOrder Order
	if err := json.Unmarshal([]byte(jsonStr), &newOrder); err != nil {
		panic(err)
	}

	fmt.Printf("\nUnmarshaled Order: %+v\n", newOrder)
	fmt.Printf("Status string: %s\n", newOrder.Status)

	// Try invalid status
	invalidJSON := `{"id": 1, "status": "invalid", "amount": 50}`
	var badOrder Order
	if err := json.Unmarshal([]byte(invalidJSON), &badOrder); err != nil {
		fmt.Printf("\nExpected error: %v\n", err)
	}
}
