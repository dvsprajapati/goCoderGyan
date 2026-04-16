package main

import "fmt"

// Interface
type Shape interface {
	Area() float64
	Name() string
}

// Struct implementing interface
type Square struct {
	Side float64
}

func (s Square) Area() float64 {
	return s.Side * s.Side
}

func (s Square) Name() string {
	return "Square"
}

type Triangle struct {
	Base   float64
	Height float64
}

func (t Triangle) Area() float64 {
	return 0.5 * t.Base * t.Height
}

func (t Triangle) Name() string {
	return "Triangle"
}

// Struct containing interface
type ShapeContainer struct {
	Shape Shape
	Color string
}

func (sc ShapeContainer) Describe() string {
	return fmt.Sprintf("%s with area %.2f, colored %s",
		sc.Shape.Name(), sc.Shape.Area(), sc.Color)
}

// Factory returning interface
func NewShape(shapeType string, dimensions ...float64) Shape {
	switch shapeType {
	case "square":
		if len(dimensions) > 0 {
			return Square{Side: dimensions[0]}
		}
	case "triangle":
		if len(dimensions) > 1 {
			return Triangle{Base: dimensions[0], Height: dimensions[1]}
		}
	}
	return nil
}

func main() {
	// Create shapes
	square := Square{Side: 5}
	triangle := Triangle{Base: 4, Height: 3}

	// Store in interface slice
	shapes := []Shape{square, triangle}

	fmt.Println("Shapes:")
	for _, shape := range shapes {
		fmt.Printf("- %s: Area = %.2f\n", shape.Name(), shape.Area())
	}

	// Shape container
	container := ShapeContainer{
		Shape: square,
		Color: "blue",
	}

	fmt.Println("\nContainer:", container.Describe())

	// Factory usage
	shape1 := NewShape("square", 10)
	shape2 := NewShape("triangle", 6, 8)

	if shape1 != nil {
		fmt.Printf("\nFactory created: %s, Area: %.2f\n",
			shape1.Name(), shape1.Area())
	}

	if shape2 != nil {
		fmt.Printf("Factory created: %s, Area: %.2f\n",
			shape2.Name(), shape2.Area())
	}
}
