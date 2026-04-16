package main

import (
	"fmt"
	"strings"
)

// Advanced Generic Patterns

// 1. Generic function with type switch
func Describe[T any](value T) string {
	switch v := any(value).(type) {
	case int:
		return fmt.Sprintf("Integer: %d", v)
	case string:
		return fmt.Sprintf("String: %s (length: %d)", v, len(v))
	case bool:
		return fmt.Sprintf("Boolean: %v", v)
	default:
		return fmt.Sprintf("Unknown type: %T", v)
	}
}

// 2. Generic higher-order functions
func Map[T any, U any](slice []T, fn func(T) U) []U {
	result := make([]U, len(slice))
	for i, v := range slice {
		result[i] = fn(v)
	}
	return result
}

func Filter[T any](slice []T, fn func(T) bool) []T {
	result := make([]T, 0, len(slice))
	for _, v := range slice {
		if fn(v) {
			result = append(result, v)
		}
	}
	return result
}

func Reduce[T any, U any](slice []T, initial U, fn func(U, T) U) U {
	result := initial
	for _, v := range slice {
		result = fn(result, v)
	}
	return result
}

// 3. Generic constraint with method sets
type Formatter interface {
	Format() string
}

func FormatAll[T Formatter](items []T) []string {
	result := make([]string, len(items))
	for i, item := range items {
		result[i] = item.Format()
	}
	return result
}

type Email struct {
	Address string
}

func (e Email) Format() string {
	return fmt.Sprintf("Email: %s", e.Address)
}

type Phone struct {
	Number string
}

func (p Phone) Format() string {
	return fmt.Sprintf("Phone: %s", p.Number)
}

// 4. Generic type aliases and constraints
type Processor[T any] func(T) T

func ProcessItems[T any](items []T, processor Processor[T]) []T {
	result := make([]T, len(items))
	for i, item := range items {
		result[i] = processor(item)
	}
	return result
}

// 5. Generic with pointer receivers
type Cache[T any] struct {
	data map[string]T
}

func NewCache[T any]() *Cache[T] {
	return &Cache[T]{
		data: make(map[string]T),
	}
}

func (c *Cache[T]) Set(key string, value T) {
	c.data[key] = value
}

func (c *Cache[T]) Get(key string) (T, bool) {
	value, exists := c.data[key]
	return value, exists
}

// 6. Generic with embedded types
type Response[T any] struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Data    T      `json:"data,omitempty"`
}

func NewSuccessResponse[T any](data T) Response[T] {
	return Response[T]{
		Success: true,
		Message: "Operation successful",
		Data:    data,
	}
}

func NewErrorResponse[T any](message string) Response[T] {
	var zero T
	return Response[T]{
		Success: false,
		Message: message,
		Data:    zero,
	}
}

func main() {
	// Type description
	fmt.Println("Type descriptions:")
	fmt.Println(Describe(42))
	fmt.Println(Describe("hello"))
	fmt.Println(Describe(true))

	// Higher-order functions
	numbers := []int{1, 2, 3, 4, 5}

	squared := Map(numbers, func(x int) int {
		return x * x
	})
	fmt.Println("\nSquared:", squared)

	evenNumbers := Filter(numbers, func(x int) bool {
		return x%2 == 0
	})
	fmt.Println("Even numbers:", evenNumbers)

	sum := Reduce(numbers, 0, func(acc, x int) int {
		return acc + x
	})
	fmt.Println("Sum:", sum)

	// Formatter interface
	contacts := []Formatter{
		Email{"alice@example.com"},
		Phone{"+1234567890"},
	}
	formatted := FormatAll(contacts)
	fmt.Println("\nFormatted contacts:", formatted)

	// Processor type alias
	uppercase := Processor[string](strings.ToUpper)
	words := []string{"hello", "world", "golang"}
	processed := ProcessItems(words, uppercase)
	fmt.Println("Uppercase:", processed)

	// Cache with generics
	cache := NewCache[int]()
	cache.Set("answer", 42)
	if value, found := cache.Get("answer"); found {
		fmt.Println("Cached answer:", value)
	}

	// Response pattern
	userResponse := NewSuccessResponse(map[string]string{
		"name":  "Alice",
		"email": "alice@example.com",
	})
	fmt.Printf("\nSuccess Response: %+v\n", userResponse)

	errorResponse := NewErrorResponse[[]int]("User not found")
	fmt.Printf("Error Response: %+v\n", errorResponse)
}
