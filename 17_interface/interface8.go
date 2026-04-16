package main

import "fmt"

// Interface Implementation with Pointer vs Value Receivers
type Describer interface {
	Describe() string
}

type NameChanger interface {
	ChangeName(string)
}

// Struct with value receiver methods
type Person struct {
	Name string
	Age  int
}

// Value receiver - Person implements Describer
func (p Person) Describe() string {
	return fmt.Sprintf("%s is %d years old", p.Name, p.Age)
}

// Pointer receiver - *Person implements NameChanger
func (p *Person) ChangeName(newName string) {
	p.Name = newName
}

// Another example
type Counter struct {
	value int
}

// Both value and pointer receivers
func (c Counter) GetValue() int {
	return c.value
}

func (c *Counter) Increment() {
	c.value++
}

func (c Counter) IsEven() bool {
	return c.value%2 == 0
}

func main() {
	// Value type Person
	p1 := Person{"Alice", 30}

	// This works: value can call value receiver method
	fmt.Println(p1.Describe())

	// This doesn't work: value cannot call pointer receiver method
	// p1.ChangeName("Alicia") // Compile error

	// But this works: Go automatically takes address
	(&p1).ChangeName("Alicia")
	fmt.Println("After change:", p1.Describe())

	// Interface assignment rules:
	var d Describer

	// Value can be assigned to interface (value receiver method)
	d = p1
	fmt.Println("Via interface:", d.Describe())

	// Pointer can also be assigned
	d = &p1
	fmt.Println("Via pointer interface:", d.Describe())

	var nc NameChanger
	// Only pointer can be assigned (pointer receiver method)
	// nc = p1 // Compile error - p1 doesn't implement NameChanger
	nc = &p1 // This works
	nc.ChangeName("Alice Smith")
	fmt.Println("Final name:", p1.Name)

	// Counter example
	counter := Counter{value: 0}

	var getter interface{ GetValue() int } = counter
	var incrementer interface{ Increment() } = &counter

	fmt.Printf("\nCounter value: %d\n", getter.GetValue())
	incrementer.(interface{ Increment() }).Increment()
	fmt.Printf("After increment: %d\n", counter.GetValue())

	// Method set summary:
	// - Type T has methods with value receivers
	// - Type *T has methods with both value AND pointer receivers
}
