package main

import "fmt"

// 10. Type-safe enum pattern with unexported type

type direction struct {
	name string
	x, y int
}

// Enum values as exported variables
var (
	North = direction{name: "NORTH", x: 0, y: -1}
	South = direction{name: "SOUTH", x: 0, y: 1}
	East  = direction{name: "EAST", x: 1, y: 0}
	West  = direction{name: "WEST", x: -1, y: 0}
)

func (d direction) String() string {
	return d.name
}

func (d direction) Move(x, y int) (int, int) {
	return x + d.x, y + d.y
}

// 11. Enum with methods and validation
type TrafficLight interface {
	Next() TrafficLight
	Action() string
	Duration() int
}

type trafficLightState struct {
	name     string
	next     *trafficLightState
	action   string
	duration int
}

var (
	redLight = &trafficLightState{
		name:     "RED",
		action:   "STOP",
		duration: 30,
	}

	yellowLight = &trafficLightState{
		name:     "YELLOW",
		action:   "CAUTION",
		duration: 5,
	}

	greenLight = &trafficLightState{
		name:     "GREEN",
		action:   "GO",
		duration: 25,
	}
)

func init() {
	// Set up circular references
	redLight.next = greenLight
	yellowLight.next = redLight
	greenLight.next = yellowLight
}

func (t *trafficLightState) Next() TrafficLight {
	return t.next
}

func (t *trafficLightState) Action() string {
	return t.action
}

func (t *trafficLightState) Duration() int {
	return t.duration
}

func (t *trafficLightState) String() string {
	return t.name
}

// Export as constants
var (
	Red    TrafficLight = redLight
	Yellow TrafficLight = yellowLight
	Green  TrafficLight = greenLight
)

func main() {
	// Direction enum
	currentDir := North
	fmt.Printf("Direction: %s\n", currentDir)

	x, y := 10, 10
	newX, newY := currentDir.Move(x, y)
	fmt.Printf("Move from (%d, %d) to (%d, %d)\n", x, y, newX, newY)

	// Traffic light enum
	light := Red
	fmt.Println("\nTraffic Light Sequence:")

	for i := 0; i < 6; i++ {
		fmt.Printf("  %s: %s (Duration: %d seconds)\n",
			light, light.Action(), light.Duration())
		light = light.Next()
	}
}
