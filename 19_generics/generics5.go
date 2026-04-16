package main

import (
	"fmt"
)

// Generic Interfaces

// 1. Generic interface
type Repository[T any] interface {
	GetAll() []T
	GetByID(id int) (T, error)
	Save(item T) error
	Delete(id int) error
}

// 2. Generic interface with constraints
type Calculator[T ~int | ~float64] interface {
	Add(a, b T) T
	Subtract(a, b T) T
	Multiply(a, b T) T
	Divide(a, b T) (T, error)
}

// Implementation of generic interface
type InMemoryRepository[T any] struct {
	items  map[int]T
	nextID int
}

func NewInMemoryRepository[T any]() *InMemoryRepository[T] {
	return &InMemoryRepository[T]{
		items:  make(map[int]T),
		nextID: 1,
	}
}

func (r *InMemoryRepository[T]) GetAll() []T {
	result := make([]T, 0, len(r.items))
	for _, item := range r.items {
		result = append(result, item)
	}
	return result
}

func (r *InMemoryRepository[T]) GetByID(id int) (T, error) {
	item, exists := r.items[id]
	if !exists {
		var zero T
		return zero, fmt.Errorf("item with id %d not found", id)
	}
	return item, nil
}

func (r *InMemoryRepository[T]) Save(item T) error {
	r.items[r.nextID] = item
	r.nextID++
	return nil
}

func (r *InMemoryRepository[T]) Delete(id int) error {
	if _, exists := r.items[id]; !exists {
		return fmt.Errorf("item with id %d not found", id)
	}
	delete(r.items, id)
	return nil
}

// 3. Generic type implementing interface
type IntCalculator struct{}

func (c IntCalculator) Add(a, b int) int {
	return a + b
}

func (c IntCalculator) Subtract(a, b int) int {
	return a - b
}

func (c IntCalculator) Multiply(a, b int) int {
	return a * b
}

func (c IntCalculator) Divide(a, b int) (int, error) {
	if b == 0 {
		return 0, fmt.Errorf("division by zero")
	}
	return a / b, nil
}

// 4. Function accepting generic interface
func ProcessRepository[T any](repo Repository[T]) {
	items := repo.GetAll()
	fmt.Printf("Total items: %d\n", len(items))

	for i, item := range items {
		fmt.Printf("Item %d: %v\n", i, item)
	}
}

func main() {
	// Using generic repository
	userRepo := NewInMemoryRepository[string]()
	userRepo.Save("Alice")
	userRepo.Save("Bob")
	userRepo.Save("Charlie")

	fmt.Println("All users:")
	for i, user := range userRepo.GetAll() {
		fmt.Printf("  %d: %s\n", i+1, user)
	}

	// Using interface function
	ProcessRepository(userRepo)

	// Calculator implementation
	fmt.Println("\n=== Calculator ===")
	calc := IntCalculator{}

	fmt.Println("10 + 5 =", calc.Add(10, 5))
	fmt.Println("10 - 5 =", calc.Subtract(10, 5))
	fmt.Println("10 * 5 =", calc.Multiply(10, 5))

	if result, err := calc.Divide(10, 5); err == nil {
		fmt.Println("10 / 5 =", result)
	}
}
