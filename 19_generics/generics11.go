// 1. Container pattern
type Container[T any] struct {
	items []T
}

// 2. Function overloading pattern
func Transform[T any](items []T, fn func(T) T) []T {
	result := make([]T, len(items))
	for i, item := range items {
		result[i] = fn(item)
	}
	return result
}

// 3. Builder pattern
type Query[T any] struct {
	filters []func(T) bool
}

// 4. Repository pattern
type Repository[T any] interface {
	Find(id int) (T, error)
	Save(item T) error
}

// 5. Option pattern
type Option[T any] func(*T)