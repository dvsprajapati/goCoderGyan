// https://www.youtube.com/watch?v=MmcBtpVH3t4&list=PLm-0VhU-Ztlq36F4yYBbmAqq81M1NuWE3&index=19

package main

import "fmt"

type Printer interface {
	Prints()
}

type Person struct {
	Name string
	Age  int
}

func (p Person) Prints() {
	fmt.Println("Name of a person", p.Name)
	fmt.Println("Age of a person", p.Age)
}

func PrintPersonDetails(p Printer) {
	p.Prints() // Calls interface method
}

func main() {
	p := Person{
		Name: "divyesh",
		Age:  38,
	}
	// This works because Person implements Printer interface
	PrintPersonDetails(p) // Implicit conversion to Printer interface
	// What really happens:
	// 1. Go creates an interface value containing:
	//    - Type: *Person (concrete type)
	//    - Value: pointer to p
	// 2. Then calls the interface method

	// Direct call - compiler knows exact method
	p.Prints()
	// What really happens:
	// 1. Compiler knows p is Person type
	// 2. Directly calls Person.Prints() method
	// 3. No interface conversion needed
}

// ┌─────────────────────────────────────────────────────────┐
// │                         STACK                           │
// ├─────────────────────────────────────────────────────────┤
// │  Person instance (p)                                    │
// │  ┌─────────────────────┐                                │
// │  │ Name: "divyesh"     │                                │
// │  │ Age:  38            │                                │
// │  └─────────────────────┘                                │
// │         │                                               │
// │  PrintPersonDetails(p) call:                            │
// │         ▼                                               │
// │  ┌─────────────────────┐    Interface Dispatch          │
// │  │ Interface value     │    ┌───────────────────────┐   │
// │  │  - Type: *Person    │───▶│ Method Table         │    │
// │  │  - Value: &p        │    │  - Prints() method   │    │
// │  └─────────────────────┘    └───────────────────────┘   │
// │         │                                    │          │
// │         └────────────────────────────────────┘          │
// │                                    Calls Person.Prints()│
// │                                                         │
// │  p.Prints() call:                                       │
// │         │                                               │
// │         ▼                                               │
// │  Direct method call - no interface conversion           │
// └─────────────────────────────────────────────────────────┘
