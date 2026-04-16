package main

import (
	"fmt"
	"math"
)

// Struct Methods (Recap with More Examples)

type Rectangle struct {
	Width  float64
	Height float64
}

type Circle struct {
	Radius float64
}

// Value receiver method
func (r Rectangle) Area() float64 {
	return r.Width * r.Height
}

func (r Rectangle) Perimeter() float64 {
	return 2 * (r.Width + r.Height)
}

func (r Rectangle) IsSquare() bool {
	return r.Width == r.Height
}

// Pointer receiver method
func (r *Rectangle) Scale(factor float64) {
	r.Width *= factor
	r.Height *= factor
}

func (r *Rectangle) SetDimensions(width, height float64) {
	if width > 0 && height > 0 {
		r.Width = width
		r.Height = height
	}
}

// Circle methods
func (c Circle) Area() float64 {
	return math.Pi * c.Radius * c.Radius
}

func (c Circle) Circumference() float64 {
	return 2 * math.Pi * c.Radius
}

func (c *Circle) SetRadius(radius float64) {
	if radius > 0 {
		c.Radius = radius
	}
}

// Method with multiple return values
func (r Rectangle) Dimensions() (float64, float64, float64) {
	return r.Width, r.Height, r.Area()
}

func main() {
	rect := Rectangle{Width: 10, Height: 5}
	circle := Circle{Radius: 7}

	// Using methods
	fmt.Printf("Rectangle Area: %.2f\n", rect.Area())
	fmt.Printf("Rectangle Perimeter: %.2f\n", rect.Perimeter())
	fmt.Println("Is square?", rect.IsSquare())

	fmt.Printf("\nCircle Area: %.2f\n", circle.Area())
	fmt.Printf("Circle Circumference: %.2f\n", circle.Circumference())

	// Using pointer receiver methods
	rect.Scale(2)
	fmt.Printf("\nAfter scaling: Width=%.2f, Height=%.2f\n", rect.Width, rect.Height)

	circle.SetRadius(10)
	fmt.Printf("Updated circle area: %.2f\n", circle.Area())

	// Multiple return values
	width, height, area := rect.Dimensions()
	fmt.Printf("\nDimensions: Width=%.2f, Height=%.2f, Area=%.2f\n", width, height, area)
}
