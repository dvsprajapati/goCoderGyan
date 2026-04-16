package main

import (
	"fmt"
	"math"
)

// Define interfaces
type Shape interface {
	Area() float64
	Perimeter() float64
}
type Printable interface {
	Print()
}

// Implement interfaces
type Rectangle struct {
	Width, Height float64
}

func (r Rectangle) Area() float64 {
	return r.Width * r.Height
}

func (r Rectangle) Perimeter() float64 {
	return 2 * (r.Width + r.Height)
}

// Rectangle also implements Printable
func (r Rectangle) Print() {
	fmt.Printf("Rectangle:width=%.2f, height=%.2f\n", r.Width, r.Height)
}

type Circle struct {
	Radius float64
}

func (c Circle) Area() float64 {
	return math.Pi * c.Radius * c.Radius
}

func (c Circle) Perimeter() float64 {
	return 2 * math.Pi * c.Radius
}

func (c Circle) Print() {
	fmt.Printf("Circle Radius=%2.f\n", c.Radius)
}

func main() {
	rect := Rectangle{Width: 65, Height: 50}
	circle := Circle{Radius: 7}

	// 1. Direct Struct Access (Value Methods)
	// Advantages: No interface overhead, slightly faster
	// Disadvantages: Less flexible, tied to concrete type
	// Use when: You know the exact type at compile time

	fmt.Printf("rect Area: %.2f\n", rect.Area())               // Direct method call on struct
	fmt.Printf("rect perimeter: %.2f\n", rect.Perimeter())     // Direct method call on struct
	rect.Print()                                               // Direct method call on struct
	fmt.Printf("Circle Area: %.2f\n", circle.Area())           // Direct method call on struct
	fmt.Printf("Circle perimeter: %.2f\n", circle.Perimeter()) // Direct method call on struct
	circle.Print()

	// 2. Interface Access (Polymorphism)
	// Advantages: Enables polymorphism, abstraction, and loose coupling
	// Disadvantages: Small interface overhead (indirect call)
	// Use when: You need to work with multiple types uniformly

	// Store in interface variables
	var s Shape
	var p Printable
	// Assign Rectangle to Shape interface
	s = rect
	fmt.Printf("Rectangle area: %.2f\n", s.Area())
	fmt.Printf("Rectangle perimeter: %.2f\n", s.Perimeter())

	// Assign Rectangle to Printable interface
	p = rect
	p.Print()

	// Assign Circle to both interfaces
	s = circle
	p = circle
	fmt.Printf("\nCircle area: %.2f\n", s.Area())
	fmt.Printf("\nCircle perimeter: %.2f\n", s.Perimeter())
	p.Print()

	// Interface slice
	shapes := []Shape{rect, circle}
	fmt.Println("\nAll shapes:")
	for _, shape := range shapes {
		fmt.Printf("Area: %.2f, Perimeter: %.2f\n",
			shape.Area(), shape.Perimeter())
	}

}
