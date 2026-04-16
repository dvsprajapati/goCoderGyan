package main

import "fmt"

type Person struct {
	Name string
}

// value receiver
func (p Person) Show() {
	fmt.Println("Show:", p.Name)
}

// pointer receiver
func (p *Person) Update(newName string) {
	p.Name = newName
}

func main() {
	p1 := Person{Name: "Old"}

	p1.Show()
	p1.Update("New") // Go automatically takes address here
	p1.Show()
}
