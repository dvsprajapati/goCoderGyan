package main

import "fmt"

// https://www.youtube.com/watch?v=sEVUl3ozxVA&t=9s
type Human interface {
	getInfo()
}

type Student struct {
	rollNo int
	name   string
	marks  int
}

type Employee struct {
	id     int
	name   string
	salary float32
}

func (s Student) getInfo() {
	fmt.Println(s.rollNo, s.name, s.marks)
}

func (e Employee) getInfo() {
	fmt.Println(e.id, e.name, e.salary)
}

func main() {
	stud := Student{
		rollNo: 1,
		name:   "Divyesh",
		marks:  30,
	}
	//s.getInfo()

	empl := Employee{
		id:     25,
		name:   "Rahul",
		salary: 2000.20,
	}
	// e.getInfo()

	humans := []Human{stud, empl}

	for _, hum := range humans {
		hum.getInfo()
	}

}
