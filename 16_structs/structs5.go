package main

import (
	"encoding/json"
	"fmt"
	"time"
)

// Struct Tags and JSON Marshaling

type Product struct {
	ID         int       `json:"id" db:"product_id"`
	Name       string    `json:"name" db:"product_name"`
	Price      float64   `json:"price" db:"price"`
	Category   string    `json:"category" db:"category"`
	InStock    bool      `json:"in_stock" db:"in_stock"`
	Tags       []string  `json:"tags,omitempty" db:"-"`
	CreatedAt  time.Time `json:"created_at" db:"created_at"`
	SecretCode string    `json:"-" db:"secret_code"` // Hidden in JSON
}

type User struct {
	ID       int    `json:"id"`
	Username string `json:"username"`
	Password string `json:"-"`               // Never marshal password
	Email    string `json:"email,omitempty"` // Omit if empty
	Active   bool   `json:"active"`
	Score    *int   `json:"score,omitempty"` // Omit if nil
}

func main() {
	// Create product with struct tags
	product := Product{
		ID:         1001,
		Name:       "Laptop",
		Price:      1299.99,
		Category:   "Electronics",
		InStock:    true,
		Tags:       []string{"tech", "portable", "gaming"},
		CreatedAt:  time.Now(),
		SecretCode: "XYZ123",
	}

	// Marshal to JSON
	jsonData, err := json.MarshalIndent(product, "", "  ")
	if err != nil {
		panic(err)
	}

	fmt.Println("Product as JSON:")
	fmt.Println(string(jsonData))

	// Unmarshal JSON to struct
	jsonStr := `{
        "id": 1002,
        "name": "Smartphone",
        "price": 799.99,
        "category": "Electronics",
        "in_stock": true,
        "tags": ["mobile", "android"],
        "created_at": "2024-01-15T10:30:00Z"
    }`

	var product2 Product
	err = json.Unmarshal([]byte(jsonStr), &product2)
	if err != nil {
		panic(err)
	}

	fmt.Printf("\nUnmarshaled Product: %+v\n", product2)

	// Omitempty example
	user1 := User{
		ID:       1,
		Username: "john_doe",
		Password: "secret123",
		Active:   true,
	}

	user2 := User{
		ID:       2,
		Username: "jane_smith",
		Password: "secret456",
		Email:    "jane@example.com",
		Active:   true,
		Score:    nil, // Will be omitted
	}

	user3 := User{
		ID:       3,
		Username: "bob",
		Password: "secret789",
		Email:    "", // Will be omitted (empty string)
		Active:   false,
	}

	users := []User{user1, user2, user3}
	usersJSON, _ := json.MarshalIndent(users, "", "  ")
	fmt.Println("\nUsers (with omitempty):")
	fmt.Println(string(usersJSON))
}
