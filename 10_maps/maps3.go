package main

import "fmt"

func main() {

	// Uses struct with map

	type Point struct {
		x, y int
	}
	points := make(map[Point]string)
	points[Point{1, 2}] = "First"
	points[Point{3, 4}] = "Second"
	fmt.Println(points)

	//Nested maps
	students := map[string]map[string]float64{
		"Alice": {
			"maths":   65.00,
			"science": 70.00,
		},
		"Kerry": {
			"history": 55.5,
		},
	}

	fmt.Println(students)
	fmt.Println("\n=== Nested Map ===")
	fmt.Println("Alice's Math score:", students["Alice"]["maths"])
}
