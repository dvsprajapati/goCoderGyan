package main

import "fmt"

// struct embedding

type Person struct {
	FirstName string
	LastName  string
	Age       int
	Email     string
}

// Nested structs
type Address struct {
	Street  string
	City    string
	ZipCode string
	Country string
}

type Contact struct {
	Phone   string
	Email   string
	Website string
}

// Embedded structs (composition)
type Employee struct {
	Person     // Embedded struct (anonymous field)
	Address    // Another embedded struct
	Contact    // Nested (not embedded)
	EmployeeID string
	Department string
	Salary     float64
}

func main() {
	// Create nested struct
	addr := Address{
		Street:  "123 Main St",
		City:    "San Francisco",
		ZipCode: "94105",
		Country: "USA",
	}

	// Create employee with embedded structs
	emp := Employee{
		Person: Person{
			FirstName: "Alice",
			LastName:  "Johnson",
			Age:       28,
			Email:     "alice@company.com",
		},
		Address: addr, // Embedded
		Contact: Contact{ // Nested
			Phone:   "+1-555-1234",
			Email:   "alice.j@company.com",
			Website: "alicejohnson.dev",
		},
		EmployeeID: "EMP001",
		Department: "Engineering",
		Salary:     85000.00,
	}

	fmt.Printf("Employee: %+v\n\n", emp)

	// Accessing fields from embedded structs
	fmt.Println("Direct access (promoted fields):")
	fmt.Println("Name:", emp.FirstName) // From Person
	fmt.Println("City:", emp.City)      // From Address

	// Explicit access
	fmt.Println("\nExplicit access:")
	fmt.Println("Name:", emp.Person.FirstName)
	fmt.Println("Street:", emp.Address.Street)
	fmt.Println("Work Email:", emp.Contact.Email) // Note: Contact is not embedded

	// Nested struct modification
	emp.Address.City = "New York"
	emp.Contact.Phone = "+1-555-5678"

	fmt.Printf("\nUpdated Employee: %+v\n", emp)
}
