package main

import (
	"fmt"
	"strconv"
)

// Interface Satisfaction and Type Switches

// Interface definition
type Stringer interface {
	String() string
}

type IntConverter interface {
	ToInt() (int, error)
}

// Custom types
type MyInt int

func (mi MyInt) String() string {
	return fmt.Sprintf("MyInt: %d", mi)
}

func (mi MyInt) ToInt() (int, error) {
	return int(mi), nil
}

type MyString string

func (ms MyString) String() string {
	return string(ms)
}

func (ms MyString) ToInt() (int, error) {
	// Try to convert string to int
	return strconv.Atoi(string(ms))
}

// Interface satisfaction check at runtime
func processValue(v interface{}) {
	fmt.Printf("\nProcessing value: %v (type: %T)\n", v, v)

	// Type switch on interface
	switch val := v.(type) {
	case Stringer:
		fmt.Printf("It's a Stringer: %s\n", val.String())

		// Check if it also satisfies IntConverter
		if ic, ok := val.(IntConverter); ok {
			if num, err := ic.ToInt(); err == nil {
				fmt.Printf("Can convert to int: %d\n", num)
			}
		}
	case int:
		fmt.Printf("It's an int: %d\n", val)
	case string:
		fmt.Printf("It's a string: %s\n", val)
	default:
		fmt.Println("Unknown type")
	}
}

// Check interface satisfaction
func printIfStringer(v interface{}) {
	if s, ok := v.(Stringer); ok {
		fmt.Println("Is Stringer:", s.String())
	} else {
		fmt.Println("Not a Stringer")
	}
}

func main() {
	// Create values
	mi := MyInt(42)
	ms := MyString("123")
	msInvalid := MyString("abc")

	// Process different values
	processValue(mi)
	processValue(ms)
	processValue(msInvalid)
	processValue(100)
	processValue("hello")
	processValue(3.14)

	// Check interface satisfaction
	fmt.Println("\nInterface satisfaction:")
	printIfStringer(mi)
	printIfStringer(ms)
	printIfStringer(100)

	// Multiple interface variables
	var s1 Stringer = mi
	var s2 Stringer = ms

	fmt.Printf("\nStringer 1: %s\n", s1.String())
	fmt.Printf("Stringer 2: %s\n", s2.String())

	// Check additional interface
	if ic, ok := s1.(IntConverter); ok {
		num, _ := ic.ToInt()
		fmt.Printf("s1 as int: %d\n", num)
	}
}
