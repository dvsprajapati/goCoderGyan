package main

import (
	"encoding/json"
	"fmt"
	"sort"
)

// Real-World Examples

// 1. Generic API Client
type APIClient[T any] struct {
	baseURL string
}

func NewAPIClient[T any](baseURL string) *APIClient[T] {
	return &APIClient[T]{baseURL: baseURL}
}

func (c *APIClient[T]) Get(path string) (T, error) {
	// Simulate HTTP request
	fmt.Printf("GET %s%s\n", c.baseURL, path)

	var result T
	// In real implementation, you would unmarshal JSON response
	return result, nil
}

func (c *APIClient[T]) Post(path string, data T) error {
	// Simulate HTTP request
	jsonData, _ := json.Marshal(data)
	fmt.Printf("POST %s%s\n", c.baseURL, path)
	fmt.Printf("Data: %s\n", string(jsonData))
	return nil
}

// 2. Generic Pagination
type PaginatedResponse[T any] struct {
	Page       int `json:"page"`
	PageSize   int `json:"page_size"`
	TotalItems int `json:"total_items"`
	TotalPages int `json:"total_pages"`
	Items      []T `json:"items"`
}

func (pr *PaginatedResponse[T]) HasNext() bool {
	return pr.Page < pr.TotalPages
}

func (pr *PaginatedResponse[T]) HasPrev() bool {
	return pr.Page > 1
}

// 3. Generic Validation
type Validator[T any] interface {
	Validate(T) error
}

type ValidationRule[T any] func(T) error

type GenericValidator[T any] struct {
	rules []ValidationRule[T]
}

func NewValidator[T any]() *GenericValidator[T] {
	return &GenericValidator[T]{}
}

func (v *GenericValidator[T]) AddRule(rule ValidationRule[T]) {
	v.rules = append(v.rules, rule)
}

func (v *GenericValidator[T]) Validate(value T) error {
	for _, rule := range v.rules {
		if err := rule(value); err != nil {
			return err
		}
	}
	return nil
}

// 4. Generic Sorting
type Sortable[T any] interface {
	Len() int
	Less(i, j int) bool
	Swap(i, j int)
}

func Sort[T any](items []T, less func(a, b T) bool) {
	sort.Slice(items, func(i, j int) bool {
		return less(items[i], items[j])
	})
}

// 5. Generic Builder Pattern
type QueryBuilder[T any] struct {
	table   string
	filters []string
	limit   int
	offset  int
	orderBy string
}

func NewQueryBuilder[T any](table string) *QueryBuilder[T] {
	return &QueryBuilder[T]{
		table: table,
		limit: 100,
	}
}

func (qb *QueryBuilder[T]) Where(condition string) *QueryBuilder[T] {
	qb.filters = append(qb.filters, condition)
	return qb
}

func (qb *QueryBuilder[T]) Limit(n int) *QueryBuilder[T] {
	qb.limit = n
	return qb
}

func (qb *QueryBuilder[T]) Build() string {
	// Build SQL query
	query := fmt.Sprintf("SELECT * FROM %s", qb.table)

	if len(qb.filters) > 0 {
		query += " WHERE "
		for i, filter := range qb.filters {
			if i > 0 {
				query += " AND "
			}
			query += filter
		}
	}

	if qb.orderBy != "" {
		query += " ORDER BY " + qb.orderBy
	}

	if qb.limit > 0 {
		query += fmt.Sprintf(" LIMIT %d", qb.limit)
	}

	return query
}

func main() {
	// API Client example
	fmt.Println("=== API Client ===")
	userClient := NewAPIClient[map[string]interface{}]("https://api.example.com")
	userClient.Get("/users/1")

	newUser := map[string]interface{}{
		"name":  "Alice",
		"email": "alice@example.com",
	}
	userClient.Post("/users", newUser)

	// Pagination example
	fmt.Println("\n=== Pagination ===")
	usersResponse := PaginatedResponse[string]{
		Page:       1,
		PageSize:   10,
		TotalItems: 100,
		TotalPages: 10,
		Items:      []string{"Alice", "Bob", "Charlie"},
	}

	fmt.Printf("Has next page: %v\n", usersResponse.HasNext())
	fmt.Printf("Has prev page: %v\n", usersResponse.HasPrev())

	// Validation example
	fmt.Println("\n=== Validation ===")
	stringValidator := NewValidator[string]()
	stringValidator.AddRule(func(s string) error {
		if len(s) < 3 {
			return fmt.Errorf("string must be at least 3 characters")
		}
		return nil
	})

	if err := stringValidator.Validate("ab"); err != nil {
		fmt.Println("Validation error:", err)
	}

	if err := stringValidator.Validate("valid"); err == nil {
		fmt.Println("Validation passed!")
	}

	// Sorting example
	fmt.Println("\n=== Sorting ===")
	numbers := []int{5, 2, 8, 1, 9, 3}
	Sort(numbers, func(a, b int) bool {
		return a < b
	})
	fmt.Println("Sorted numbers:", numbers)

	strings := []string{"banana", "apple", "cherry"}
	Sort(strings, func(a, b string) bool {
		return a < b
	})
	fmt.Println("Sorted strings:", strings)

	// Query Builder example
	fmt.Println("\n=== Query Builder ===")
	query := NewQueryBuilder[any]("users").
		Where("active = true").
		Where("age > 18").
		Limit(50).
		Build()

	fmt.Println("SQL Query:", query)
}
